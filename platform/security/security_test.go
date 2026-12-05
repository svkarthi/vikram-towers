package security_test

import (
	"testing"
	"time"

	"github.com/vikram-towers/hotel-management/platform/security"
)

func TestArgon2idHasher(t *testing.T) {
	hasher := security.NewArgon2idHasher()

	hash, err := hasher.Hash("StrongPass!2026")
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	ok, err := hasher.Verify("StrongPass!2026", hash)
	if err != nil || !ok {
		t.Fatalf("expected valid password verification, ok=%v err=%v", ok, err)
	}
	ok, err = hasher.Verify("WrongPass!2026", hash)
	if err != nil || ok {
		t.Fatalf("expected invalid password to fail, ok=%v err=%v", ok, err)
	}
}

func TestJWTManager(t *testing.T) {
	mgr, err := security.NewJWTManager("0123456789abcdef0123456789abcdef", 15*time.Minute, 24*time.Hour)
	if err != nil {
		t.Fatalf("new jwt manager: %v", err)
	}

	token, _, err := mgr.IssueAccessToken("user-123", "admin@vikramtowers.local", []string{"administrator"})
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	claims, err := mgr.VerifyAccessToken(token)
	if err != nil {
		t.Fatalf("verify token: %v", err)
	}
	if claims.UserID != "user-123" || claims.Email != "admin@vikramtowers.local" || len(claims.Roles) != 1 || claims.Roles[0] != "administrator" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	raw1, hash1, _, err := mgr.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("generate refresh token: %v", err)
	}
	if security.HashOpaqueToken(raw1) != hash1 {
		t.Fatal("expected deterministic SHA-256 hash of refresh token")
	}
}

func TestFixedWindowLimiter(t *testing.T) {
	limiter := security.NewFixedWindowLimiter(2, time.Minute)
	if !limiter.Allow("127.0.0.1") {
		t.Fatal("1st request should be allowed")
	}
	if !limiter.Allow("127.0.0.1") {
		t.Fatal("2nd request should be allowed")
	}
	if limiter.Allow("127.0.0.1") {
		t.Fatal("3rd request should be rate limited")
	}
	if !limiter.Allow("10.0.0.1") {
		t.Fatal("different client IP should be allowed")
	}
}
