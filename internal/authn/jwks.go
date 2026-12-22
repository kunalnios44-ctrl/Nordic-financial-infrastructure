package authn

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/authorization"
)

var ErrInvalidToken = errors.New("invalid JWT")

type Config struct {
	Issuer string
	Audience string
	JWKSURL string
}

type Verifier struct {
	config Config
	client *http.Client
	mu sync.RWMutex
	keys map[string]*rsa.PublicKey
	expiresAt time.Time
}

type jwksDocument struct {
	Keys []struct {
		Kty string `json:"kty"`
		Use string `json:"use"`
		Alg string `json:"alg"`
		Kid string `json:"kid"`
		N string `json:"n"`
		E string `json:"e"`
	} `json:"keys"`
}

type claims struct {
	Issuer string `json:"iss"`
	Subject string `json:"sub"`
	Audience json.RawMessage `json:"aud"`
	Expires int64 `json:"exp"`
	NotBefore int64 `json:"nbf"`
	Role authorization.Role `json:"role"`
}

func NewVerifier(config Config) (*Verifier, error) {
	config.Issuer = strings.TrimSpace(config.Issuer)
	config.Audience = strings.TrimSpace(config.Audience)
	config.JWKSURL = strings.TrimSpace(config.JWKSURL)
	if config.Issuer == "" || config.Audience == "" || config.JWKSURL == "" {
		return nil, errors.New("JWT_ISSUER, JWT_AUDIENCE, and JWT_JWKS_URL are required")
	}
	parsed, err := url.Parse(config.JWKSURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return nil, errors.New("JWT_JWKS_URL must be an absolute HTTPS URL")
	}
	return &Verifier{config: config, client: &http.Client{Timeout: 5 * time.Second}, keys: make(map[string]*rsa.PublicKey)}, nil
}

func (v *Verifier) Warmup(ctx context.Context) error { return v.refresh(ctx) }

func (v *Verifier) Verify(ctx context.Context, token string) (authorization.Principal, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 { return authorization.Principal{}, ErrInvalidToken }
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil { return authorization.Principal{}, ErrInvalidToken }
	var header struct {
		Algorithm string `json:"alg"`
		KeyID string `json:"kid"`
	}
	if json.Unmarshal(headerBytes, &header) != nil || header.Algorithm != "RS256" || header.KeyID == "" {
		return authorization.Principal{}, ErrInvalidToken
	}
	key, ok := v.key(header.KeyID)
	if !ok {
		if err := v.refresh(ctx); err != nil { return authorization.Principal{}, ErrInvalidToken }
		key, ok = v.key(header.KeyID)
		if !ok { return authorization.Principal{}, ErrInvalidToken }
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil { return authorization.Principal{}, ErrInvalidToken }
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature); err != nil {
		return authorization.Principal{}, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil { return authorization.Principal{}, ErrInvalidToken }
	var parsed claims
	if json.Unmarshal(payload, &parsed) != nil { return authorization.Principal{}, ErrInvalidToken }
	now := time.Now().Unix()
	if parsed.Issuer != v.config.Issuer || strings.TrimSpace(parsed.Subject) == "" || parsed.Expires <= now ||
		(parsed.NotBefore != 0 && parsed.NotBefore > now) || !hasAudience(parsed.Audience, v.config.Audience) {
		return authorization.Principal{}, ErrInvalidToken
	}
	principal := authorization.Principal{SubjectID: parsed.Subject, Role: parsed.Role}
	if err := authorization.Authorize(principal, authorization.PermAccountRead); err != nil &&
		!errors.Is(err, authorization.ErrForbidden) {
		return authorization.Principal{}, ErrInvalidToken
	}
	return principal, nil
}

func hasAudience(raw json.RawMessage, expected string) bool {
	var single string
	if json.Unmarshal(raw, &single) == nil { return single == expected }
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		for _, item := range many { if item == expected { return true } }
	}
	return false
}

func (v *Verifier) key(kid string) (*rsa.PublicKey, bool) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	key, ok := v.keys[kid]
	return key, ok && time.Now().Before(v.expiresAt)
}

func (v *Verifier) refresh(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.config.JWKSURL, nil)
	if err != nil { return err }
	resp, err := v.client.Do(req)
	if err != nil { return fmt.Errorf("fetch JWKS: %w", err) }
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK { return fmt.Errorf("fetch JWKS: HTTP %d", resp.StatusCode) }
	body, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil {
		return fmt.Errorf("read JWKS: %w", err)
	}
	if len(body) > 1<<20 {
		return errors.New("JWKS response exceeds 1 MiB")
	}
	var document jwksDocument
	if err := json.Unmarshal(body, &document); err != nil {
		return fmt.Errorf("decode JWKS: %w", err)
	}
	keys := make(map[string]*rsa.PublicKey)
	for _, item := range document.Keys {
		if item.Kty != "RSA" || (item.Use != "" && item.Use != "sig") ||
			(item.Alg != "" && item.Alg != "RS256") || item.Kid == "" { continue }
		modulus, errN := base64.RawURLEncoding.DecodeString(item.N)
		exponent, errE := base64.RawURLEncoding.DecodeString(item.E)
		if errN != nil || errE != nil || len(modulus) == 0 || len(exponent) == 0 { continue }
		e := new(big.Int).SetBytes(exponent)
		if !e.IsInt64() || e.Int64() < 3 || e.Int64() > 1<<31-1 { continue }
		key := &rsa.PublicKey{N: new(big.Int).SetBytes(modulus), E: int(e.Int64())}
		if key.N.BitLen() < 2048 { continue }
		keys[item.Kid] = key
	}
	if len(keys) == 0 { return errors.New("JWKS contains no supported RSA signing keys") }
	v.mu.Lock()
	v.keys = keys
	v.expiresAt = time.Now().Add(5 * time.Minute)
	v.mu.Unlock()
	return nil
}
