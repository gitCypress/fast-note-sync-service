// FORK-OWNED(DS-002): bounded single-flight JWKS cache regression tests.
package oauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestJWKSCacheConcurrencyRotationAndExpiry(t *testing.T) {
	key1, key2 := newTestRSAKey(t), newTestRSAKey(t)
	var hits atomic.Int32
	var body atomic.Value
	body.Store(testJWKS("one", &key1.PublicKey))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(body.Load().(string)))
	}))
	defer server.Close()
	verifier := NewJWTVerifier(JWTVerifierConfig{JWKSURL: server.URL})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := verifier.publicKeyForKID(context.Background(), "one"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got := hits.Load(); got != 1 {
		t.Fatalf("requests = %d, want 1", got)
	}
	for i := 0; i < 20; i++ {
		_, _ = verifier.publicKeyForKID(context.Background(), "unknown")
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("unknown IDs caused %d requests", got)
	}
	body.Store(testJWKS("two", &key2.PublicKey))
	verifier.mu.Lock()
	verifier.lastRefresh = time.Now().Add(-jwksRefreshCooldown)
	verifier.mu.Unlock()
	if _, err := verifier.publicKeyForKID(context.Background(), "two"); err != nil {
		t.Fatal(err)
	}
	if _, err := verifier.publicKeyForKID(context.Background(), "one"); err == nil {
		t.Fatal("removed key still accepted")
	}
	verifier.mu.Lock()
	verifier.expires = time.Now().Add(-time.Second)
	verifier.lastRefresh = time.Time{}
	verifier.mu.Unlock()
	server.Close()
	if _, err := verifier.publicKeyForKID(context.Background(), "two"); err == nil {
		t.Fatal("expired key accepted after refresh failed")
	}
}

func TestJWKSRejectsOversizeAndRedirect(t *testing.T) {
	var redirected atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { redirected.Add(1) }))
	defer target.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, target.URL, http.StatusFound)
			return
		}
		_, _ = w.Write([]byte(strings.Repeat("x", jwksMaxBytes+1)))
	}))
	defer server.Close()
	for _, path := range []string{"/redirect", "/large"} {
		verifier := NewJWTVerifier(JWTVerifierConfig{JWKSURL: server.URL + path})
		if _, err := verifier.publicKeyForKID(context.Background(), "one"); err == nil {
			t.Fatalf("%s accepted", path)
		}
	}
	if redirected.Load() != 0 {
		t.Fatal("followed redirect")
	}
}

func TestJWKSCacheHitWhileUnknownRefreshIsSlow(t *testing.T) {
	key := newTestRSAKey(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) > 1 {
			close(entered)
			<-release
		}
		_, _ = w.Write([]byte(testJWKS("one", &key.PublicKey)))
	}))
	defer server.Close()
	v := NewJWTVerifier(JWTVerifierConfig{JWKSURL: server.URL})
	if _, err := v.publicKeyForKID(context.Background(), "one"); err != nil {
		t.Fatal(err)
	}
	v.mu.Lock()
	v.lastRefresh = time.Now().Add(-jwksRefreshCooldown)
	v.mu.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := v.publicKeyForKID(ctx, "unknown"); done <- err }()
	<-entered
	hit := make(chan error, 1)
	go func() { _, err := v.publicKeyForKID(context.Background(), "one"); hit <- err }()
	select {
	case err := <-hit:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		close(release)
		t.Fatal("cached key blocked by refresh")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("cancelled waiter did not return")
	}
	close(release)
}
