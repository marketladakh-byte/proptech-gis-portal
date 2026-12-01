package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAuthenticateE2EToken(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/listings", nil)
	req.Header.Set("Authorization", "Bearer e2e-token-AGENT-agent-ochang-01")

	p, err := AuthenticateRequest(req, "secret")
	if err != nil {
		t.Fatalf("expected auth success, got %v", err)
	}
	if p.Role != RoleAgent {
		t.Fatalf("expected AGENT role, got %s", p.Role)
	}
	if p.UserID == uuid.Nil {
		t.Fatalf("expected non-nil deterministic UUID")
	}

	// Deterministic check
	p2, _ := AuthenticateRequest(req, "secret")
	if p.UserID != p2.UserID {
		t.Fatalf("expected deterministic UUID, got %s vs %s", p.UserID, p2.UserID)
	}
}

func TestAuthenticateJWT(t *testing.T) {
	secret := "test-jwt-secret"
	tok, err := SignHS256JWT(secret, "11111111-1111-1111-1111-111111111102", RoleOwner, time.Hour)
	if err != nil {
		t.Fatalf("SignHS256JWT failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/listings", nil)
	req.Header.Set("Authorization", "Bearer "+tok)

	p, err := AuthenticateRequest(req, secret)
	if err != nil {
		t.Fatalf("expected JWT auth success, got %v", err)
	}
	if p.Role != RoleOwner {
		t.Fatalf("expected OWNER, got %s", p.Role)
	}
	if p.UserID.String() != "11111111-1111-1111-1111-111111111102" {
		t.Fatalf("unexpected UUID: %s", p.UserID)
	}

	// Wrong secret must fail
	if _, err := AuthenticateRequest(req, "wrong-secret"); err == nil {
		t.Fatalf("expected error for wrong JWT secret")
	}
}

func TestAuthenticateHeadersAndUnauthenticated(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/listings", nil)
	if _, err := AuthenticateRequest(req, "secret"); err != ErrUnauthenticated {
		t.Fatalf("expected ErrUnauthenticated, got %v", err)
	}

	req.Header.Set("X-User-Role", "BUYER")
	req.Header.Set("X-User-Id", "buyer-99")
	p, err := AuthenticateRequest(req, "secret")
	if err != nil {
		t.Fatalf("expected header auth success, got %v", err)
	}
	if p.Role != RoleBuyer {
		t.Fatalf("expected BUYER, got %s", p.Role)
	}
	if HasRole(p.Role, RoleAgent, RoleOwner, RoleAdmin) {
		t.Fatalf("BUYER should not be allowed for agent/owner/admin")
	}
}
