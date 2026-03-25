package httpmw

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/jwtx"
)

func TestWithAuthRejectsMissingToken(t *testing.T) {
	t.Parallel()

	mw := New("secret")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	mw.WithAuth(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler should not be called")
	})(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestWithAuthAndRequireRolePassClaims(t *testing.T) {
	t.Parallel()

	token, err := jwtx.Sign("secret", jwtx.Claims{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   "admin",
	})
	if err != nil {
		t.Fatalf("jwtx.Sign() error = %v", err)
	}

	mw := New("secret")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	mw.WithAuth(mw.RequireRole("admin", func(w http.ResponseWriter, r *http.Request) {
		claims := ClaimsFromContext(r.Context())
		if claims.UserID != "00000000-0000-0000-0000-000000000001" {
			t.Fatalf("unexpected user id: %s", claims.UserID)
		}

		w.WriteHeader(http.StatusNoContent)
	}))(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
}

func TestRequireRoleRejectsWrongRole(t *testing.T) {
	t.Parallel()

	token, err := jwtx.Sign("secret", jwtx.Claims{
		UserID: "00000000-0000-0000-0000-000000000002",
		Role:   "user",
	})
	if err != nil {
		t.Fatalf("jwtx.Sign() error = %v", err)
	}

	mw := New("secret")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	mw.WithAuth(mw.RequireRole("admin", func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler should not be called")
	}))(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}
