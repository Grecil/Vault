package middleware

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
)

func TestClerkUserID(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	fetches := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fetches++
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]string{
			"kty": "RSA", "use": "sig", "alg": "RS256", "kid": "k1", "n": encode(key.N.Bytes()), "e": "AQAB"}}})
	}))
	defer api.Close()
	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{URL: &api.URL, Key: clerk.String("sk_test_x")}))

	token := func(signer *rsa.PrivateKey, expires time.Duration) string {
		part := func(v any) string { raw, _ := json.Marshal(v); return encode(raw) }
		now := time.Now()
		signed := part(map[string]string{"alg": "RS256", "typ": "JWT", "kid": "k1"}) + "." + part(map[string]any{
			"iss": "https://clerk.example.test", "sub": "user_1", "sid": "sess_1",
			"iat": now.Add(-time.Hour).Unix(), "nbf": now.Add(-time.Hour).Unix(), "exp": now.Add(expires).Unix()})
		sum := sha256.Sum256([]byte(signed))
		signature, _ := rsa.SignPKCS1v15(rand.Reader, signer, crypto.SHA256, sum[:])
		return "Bearer " + signed + "." + encode(signature)
	}
	stranger, _ := rsa.GenerateKey(rand.Reader, 2048)
	for name, c := range map[string]struct{ header, want string }{
		"valid": {token(key, time.Hour), "user_1"}, "expired": {token(key, -time.Minute), ""},
		"forged": {token(stranger, time.Hour), ""}, "garbage": {"Bearer x.y.z", ""}, "missing": {"", ""},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Authorization", c.header)
		if got := ClerkUserID(r); got != c.want {
			t.Errorf("%s token: got %q, want %q", name, got, c.want)
		}
	}
	if fetches != 1 {
		t.Errorf("signing keys fetched %d times, want once", fetches)
	}
}
