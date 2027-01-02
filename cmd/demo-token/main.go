// Command demo-token creates a short-lived RS256 demo token and public JWKS.
// Keep the generated private key local; publish only the public JWKS document.
package main
import (
 "crypto"
 "crypto/rand"
 "crypto/rsa"
 "crypto/sha256"
 "crypto/x509"
 "encoding/base64"
 "encoding/json"
 "encoding/pem"
 "flag"
 "fmt"
 "math/big"
 "os"
 "path/filepath"
 "strings"
 "time"
 "github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/internal/authorization"
)
type jwk struct { Kty string `json:"kty"`; Use string `json:"use"`; Alg string `json:"alg"`; Kid string `json:"kid"`; N string `json:"n"`; E string `json:"e"` }
func main() {
 issuer:=flag.String("issuer","https://demo.example.test/","JWT issuer (must match JWT_ISSUER)")
 audience:=flag.String("audience","nfi-demo","JWT audience (must match JWT_AUDIENCE)")
 subject:=flag.String("subject","demo-operator","JWT subject")
 kid:=flag.String("kid","nfi-demo-2027","JWT key ID")
 privatePath:=flag.String("private-out","demo-private.pem","local private key path; never commit")
 jwksPath:=flag.String("jwks-out","jwks.json","public JWKS output path")
 ttl:=flag.Duration("ttl",15*time.Minute,"token lifetime (maximum 24h)")
 flag.Parse()
 if strings.TrimSpace(*issuer)=="" || strings.TrimSpace(*audience)=="" || strings.TrimSpace(*subject)=="" || strings.TrimSpace(*kid)=="" || *ttl<=0 || *ttl>24*time.Hour { fatal("issuer, audience, subject and kid are required; ttl must be in (0, 24h]") }
 key,err:=rsa.GenerateKey(rand.Reader,2048); if err!=nil { fatal("generate RSA key: %v",err) }
 if err:=os.WriteFile(*privatePath,pem.EncodeToMemory(&pem.Block{Type:"RSA PRIVATE KEY",Bytes:x509.MarshalPKCS1PrivateKey(key)}),0600); err!=nil { fatal("write private key: %v",err) }
 if err:=os.MkdirAll(filepath.Dir(*jwksPath),0755); err!=nil { fatal("create JWKS directory: %v",err) }
 pub:=key.PublicKey
 doc:=struct{Keys []jwk `json:"keys"`}{[]jwk{{Kty:"RSA",Use:"sig",Alg:"RS256",Kid:*kid,N:base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),E:base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes())}}}
 data,err:=json.MarshalIndent(doc,"","  "); if err!=nil { fatal("encode JWKS: %v",err) }
 if err:=os.WriteFile(*jwksPath,append(data,'\n'),0644); err!=nil { fatal("write JWKS: %v",err) }
 now:=time.Now().UTC()
 header,_:=json.Marshal(map[string]string{"alg":"RS256","typ":"JWT","kid":*kid})
 claims,_:=json.Marshal(map[string]any{"iss":*issuer,"sub":*subject,"aud":*audience,"iat":now.Unix(),"nbf":now.Unix(),"exp":now.Add(*ttl).Unix(),"role":authorization.RoleOperator})
 unsigned:=base64.RawURLEncoding.EncodeToString(header)+"."+base64.RawURLEncoding.EncodeToString(claims)
 digest:=sha256.Sum256([]byte(unsigned))
 sig,err:=rsa.SignPKCS1v15(rand.Reader,key,crypto.SHA256,digest[:]); if err!=nil { fatal("sign JWT: %v",err) }
 fmt.Println(unsigned+"."+base64.RawURLEncoding.EncodeToString(sig))
 fmt.Fprintf(os.Stderr,"Public JWKS: %s\nPrivate key (keep local): %s\n",*jwksPath,*privatePath)
}
func fatal(format string,args ...any){fmt.Fprintf(os.Stderr,format+"\n",args...);os.Exit(1)}
