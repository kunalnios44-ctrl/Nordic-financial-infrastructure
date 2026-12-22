package authn

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/authorization"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func newTestVerifier(t *testing.T, key *rsa.PrivateKey) *Verifier {
	t.Helper()
	n := base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.PublicKey.E)).Bytes())
	jwks := fmt.Sprintf(`{"keys":[{"kty":"RSA","use":"sig","alg":"RS256","kid":"test-key","n":%q,"e":%q}]}`, n, e)
	verifier, err := NewVerifier(Config{
		Issuer: "https://issuer.example.test/",
		Audience: "banking-api",
		JWKSURL: "https://keys.example.test/.well-known/jwks.json",
	})
	if err != nil { t.Fatal(err) }
	verifier.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != verifier.config.JWKSURL { t.Fatalf("unexpected JWKS URL: %s", r.URL) }
		return &http.Response{
			StatusCode: http.StatusOK,
			Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader(jwks)),
			Request: r,
		}, nil
	})
	if err := verifier.Warmup(context.Background()); err != nil { t.Fatalf("warm up verifier: %v", err) }
	return verifier
}

func signedToken(t *testing.T, key *rsa.PrivateKey, issuer, audience, role string, exp int64) string {
	t.Helper()
	header, err := json.Marshal(map[string]string{"alg":"RS256","kid":"test-key","typ":"JWT"})
	if err != nil { t.Fatal(err) }
	payload, err := json.Marshal(map[string]any{
		"iss": issuer, "sub": "customer-123", "aud": audience,
		"exp": exp, "role": role,
	})
	if err != nil { t.Fatal(err) }
	encode := base64.RawURLEncoding.EncodeToString
	message := encode(header) + "." + encode(payload)
	digest := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil { t.Fatal(err) }
	return message + "." + encode(signature)
}

func TestVerifierAcceptsValidRS256JWT(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil { t.Fatal(err) }
	verifier := newTestVerifier(t, key)
	token := signedToken(t, key, verifier.config.Issuer, verifier.config.Audience, string(authorization.RoleOperator), time.Now().Add(time.Minute).Unix())
	principal, err := verifier.Verify(context.Background(), token)
	if err != nil { t.Fatalf("Verify() error = %v", err) }
	if principal.SubjectID != "customer-123" || principal.Role != authorization.RoleOperator {
		t.Fatalf("Verify() principal = %+v", principal)
	}
}

func TestVerifierRejectsInvalidClaimsAndSignature(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil { t.Fatal(err) }
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil { t.Fatal(err) }
	verifier := newTestVerifier(t, key)
	future := time.Now().Add(time.Minute).Unix()
	tests := []struct { name, issuer, audience, role string; exp int64; signingKey *rsa.PrivateKey }{
		{name:"wrong issuer", issuer:"https://wrong.example.test/", audience:verifier.config.Audience, role:string(authorization.RoleOperator), exp:future, signingKey:key},
		{name:"wrong audience", issuer:verifier.config.Issuer, audience:"other-api", role:string(authorization.RoleOperator), exp:future, signingKey:key},
		{name:"expired", issuer:verifier.config.Issuer, audience:verifier.config.Audience, role:string(authorization.RoleOperator), exp:time.Now().Add(-time.Minute).Unix(), signingKey:key},
		{name:"unknown role", issuer:verifier.config.Issuer, audience:verifier.config.Audience, role:"ROOT", exp:future, signingKey:key},
		{name:"wrong signing key", issuer:verifier.config.Issuer, audience:verifier.config.Audience, role:string(authorization.RoleOperator), exp:future, signingKey:otherKey},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			token := signedToken(t, test.signingKey, test.issuer, test.audience, test.role, test.exp)
			if _, err := verifier.Verify(context.Background(), token); err == nil {
				t.Fatal("Verify() error = nil, want rejection")
			}
		})
	}
}

func TestVerifierRejectsMalformedJWT(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil { t.Fatal(err) }
	verifier := newTestVerifier(t, key)
	for _, token := range []string{"", "not-a-jwt", "a.b.c", "e30.e30."} {
		if _, err := verifier.Verify(context.Background(), token); err == nil {
			t.Errorf("Verify(%q) error = nil, want rejection", token)
		}
	}
}

func TestNewVerifierRequiresHTTPSAndCompleteConfig(t *testing.T) {
	tests := []Config{
		{Issuer:"issuer", Audience:"api", JWKSURL:"http://keys.example.test/jwks"},
		{Issuer:"", Audience:"api", JWKSURL:"https://keys.example.test/jwks"},
		{Issuer:"issuer", Audience:"", JWKSURL:"https://keys.example.test/jwks"},
		{Issuer:"issuer", Audience:"api", JWKSURL:""},
	}
	for _, config := range tests {
		if _, err := NewVerifier(config); err == nil {
			t.Errorf("NewVerifier(%+v) error = nil, want rejection", config)
		}
	}
}
