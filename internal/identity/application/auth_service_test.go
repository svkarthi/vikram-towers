package application_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/vikram-towers/hotel-management/internal/identity/application"
	"github.com/vikram-towers/hotel-management/internal/identity/domain"
)

type fakeUserRepo struct {
	users map[string]domain.User
	seq   int
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: make(map[string]domain.User)}
}

func (r *fakeUserRepo) GetByID(_ context.Context, id string) (domain.User, error) {
	u, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *fakeUserRepo) GetByEmail(_ context.Context, email string) (domain.User, error) {
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *fakeUserRepo) List(_ context.Context) ([]domain.User, error) {
	out := make([]domain.User, 0, len(r.users))
	for _, u := range r.users {
		out = append(out, u)
	}
	return out, nil
}

func (r *fakeUserRepo) Create(_ context.Context, email, fullName, passwordHash string, roles []domain.Role) (domain.User, error) {
	for _, u := range r.users {
		if u.Email == email {
			return domain.User{}, domain.ErrEmailAlreadyExists
		}
	}
	r.seq++
	id := fmt.Sprintf("user-%d", r.seq)
	u := domain.User{
		ID:           id,
		Email:        email,
		FullName:     fullName,
		PasswordHash: passwordHash,
		IsActive:     true,
		Roles:        roles,
		Version:      1,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	r.users[id] = u
	return u, nil
}

func (r *fakeUserRepo) Update(_ context.Context, id, fullName string, isActive bool, roles []domain.Role, expectedVersion int) (domain.User, error) {
	u, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	if u.Version != expectedVersion {
		return domain.User{}, domain.ErrConflict
	}
	u.FullName = fullName
	u.IsActive = isActive
	u.Roles = roles
	u.Version++
	r.users[id] = u
	return u, nil
}

func (r *fakeUserRepo) UpdatePasswordHash(_ context.Context, id, passwordHash string) error {
	u, ok := r.users[id]
	if !ok {
		return domain.ErrUserNotFound
	}
	u.PasswordHash = passwordHash
	r.users[id] = u
	return nil
}

type fakeTokenRepo struct {
	tokens map[string]domain.RefreshToken
	seq    int
}

func newFakeTokenRepo() *fakeTokenRepo {
	return &fakeTokenRepo{tokens: make(map[string]domain.RefreshToken)}
}

func (r *fakeTokenRepo) Create(_ context.Context, userID, tokenHash, familyID string, expiresAt time.Time) (domain.RefreshToken, error) {
	r.seq++
	tok := domain.RefreshToken{
		ID:        fmt.Sprintf("tok-%d", r.seq),
		UserID:    userID,
		TokenHash: tokenHash,
		FamilyID:  familyID,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}
	r.tokens[tokenHash] = tok
	return tok, nil
}

func (r *fakeTokenRepo) GetByHash(_ context.Context, tokenHash string) (domain.RefreshToken, error) {
	tok, ok := r.tokens[tokenHash]
	if !ok {
		return domain.RefreshToken{}, domain.ErrInvalidToken
	}
	return tok, nil
}

func (r *fakeTokenRepo) Rotate(_ context.Context, oldTokenID, userID, newTokenHash, familyID string, expiresAt time.Time) (domain.RefreshToken, error) {
	now := time.Now().UTC()
	r.seq++
	newTok := domain.RefreshToken{
		ID:        fmt.Sprintf("tok-%d", r.seq),
		UserID:    userID,
		TokenHash: newTokenHash,
		FamilyID:  familyID,
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}
	for hash, tok := range r.tokens {
		if tok.ID == oldTokenID {
			tok.RevokedAt = &now
			tok.ReplacedByID = &newTok.ID
			r.tokens[hash] = tok
			break
		}
	}
	r.tokens[newTokenHash] = newTok
	return newTok, nil
}

func (r *fakeTokenRepo) RevokeByHash(_ context.Context, tokenHash string) error {
	if tok, ok := r.tokens[tokenHash]; ok {
		now := time.Now().UTC()
		tok.RevokedAt = &now
		r.tokens[tokenHash] = tok
	}
	return nil
}

func (r *fakeTokenRepo) RevokeFamily(_ context.Context, familyID string) error {
	now := time.Now().UTC()
	for hash, tok := range r.tokens {
		if tok.FamilyID == familyID {
			tok.RevokedAt = &now
			r.tokens[hash] = tok
		}
	}
	return nil
}

func (r *fakeTokenRepo) RevokeAllForUser(_ context.Context, userID string) error {
	now := time.Now().UTC()
	for hash, tok := range r.tokens {
		if tok.UserID == userID {
			tok.RevokedAt = &now
			r.tokens[hash] = tok
		}
	}
	return nil
}

type fakeHasher struct{}

func (fakeHasher) Hash(pw string) (string, error)       { return "hashed:" + pw, nil }
func (fakeHasher) Verify(pw, hash string) (bool, error) { return hash == "hashed:"+pw, nil }

type fakeIssuer struct{ seq int }

func (f *fakeIssuer) IssueAccessToken(userID, _ string, _ []string) (string, time.Time, error) {
	return "access:" + userID, time.Now().UTC().Add(15 * time.Minute), nil
}

func (f *fakeIssuer) GenerateRefreshToken() (string, string, time.Time, error) {
	f.seq++
	raw := fmt.Sprintf("raw-refresh-%d", f.seq)
	return raw, "hash:" + raw, time.Now().UTC().Add(24 * time.Hour), nil
}

func (f *fakeIssuer) HashRefreshToken(raw string) string { return "hash:" + raw }

type fakeAudit struct{ events []application.AuditEvent }

func (a *fakeAudit) RecordSecurityEvent(_ context.Context, ev application.AuditEvent) error {
	a.events = append(a.events, ev)
	return nil
}

func TestAuthService_LoginRefreshRotationAndReuseDetection(t *testing.T) {
	ctx := context.Background()
	users := newFakeUserRepo()
	tokens := newFakeTokenRepo()
	hasher := fakeHasher{}
	issuer := &fakeIssuer{}
	audit := &fakeAudit{}

	staffSvc := application.NewStaffService(users, tokens, hasher, audit)
	authSvc := application.NewAuthService(users, tokens, hasher, issuer, audit)

	created, err := staffSvc.CreateStaff(ctx, "", application.CreateStaffCommand{
		Email:    "Admin@VikramTowers.local",
		FullName: "Hotel Admin",
		Password: "StrongPassword123!",
		Roles:    []domain.Role{domain.RoleAdministrator},
	}, "127.0.0.1")
	if err != nil {
		t.Fatalf("create staff: %v", err)
	}
	if created.Email != "admin@vikramtowers.local" {
		t.Fatalf("expected normalized email, got %q", created.Email)
	}

	// Login succeeds
	loginRes, err := authSvc.Login(ctx, "admin@vikramtowers.local", "StrongPassword123!", "127.0.0.1")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if loginRes.AccessToken == "" || loginRes.RefreshToken == "" {
		t.Fatal("expected access and refresh tokens")
	}

	// Refresh rotates token
	refreshed, err := authSvc.Refresh(ctx, loginRes.RefreshToken, "127.0.0.1")
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if refreshed.RefreshToken == loginRes.RefreshToken {
		t.Fatal("expected rotated refresh token")
	}

	// Reusing old refresh token triggers reuse detection and revokes the new token too
	if _, err := authSvc.Refresh(ctx, loginRes.RefreshToken, "127.0.0.1"); !errors.Is(err, domain.ErrTokenReused) {
		t.Fatalf("expected ErrTokenReused, got %v", err)
	}
	if _, err := authSvc.Refresh(ctx, refreshed.RefreshToken, "127.0.0.1"); !errors.Is(err, domain.ErrTokenReused) {
		t.Fatalf("expected family revocation to block latest token too, got %v", err)
	}
}

func TestAuthService_InactiveUserCannotLogin(t *testing.T) {
	ctx := context.Background()
	users := newFakeUserRepo()
	tokens := newFakeTokenRepo()
	staffSvc := application.NewStaffService(users, tokens, fakeHasher{}, &fakeAudit{})
	authSvc := application.NewAuthService(users, tokens, fakeHasher{}, &fakeIssuer{}, &fakeAudit{})

	u, err := staffSvc.CreateStaff(ctx, "", application.CreateStaffCommand{
		Email:    "desk@vikramtowers.local",
		FullName: "Front Desk",
		Password: "StrongPassword123!",
		Roles:    []domain.Role{domain.RoleReceptionist},
	}, "127.0.0.1")
	if err != nil {
		t.Fatalf("create staff: %v", err)
	}

	if _, err := staffSvc.UpdateStaff(ctx, "admin", application.UpdateStaffCommand{
		UserID:          u.ID,
		FullName:        u.FullName,
		IsActive:        false,
		Roles:           u.Roles,
		ExpectedVersion: u.Version,
	}, "127.0.0.1"); err != nil {
		t.Fatalf("deactivate staff: %v", err)
	}

	if _, err := authSvc.Login(ctx, "desk@vikramtowers.local", "StrongPassword123!", "127.0.0.1"); !errors.Is(err, domain.ErrUserInactive) {
		t.Fatalf("expected ErrUserInactive, got %v", err)
	}
}
