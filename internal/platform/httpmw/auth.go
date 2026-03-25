package httpmw

import (
	"context"
	"net/http"
	"strings"

	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/httpx"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/jwtx"
)

type Claims struct {
	UserID string
	Role   string
}

type claimsContextKey struct{}

type Middleware struct {
	jwtSecret string
}

func New(jwtSecret string) *Middleware {
	return &Middleware{jwtSecret: jwtSecret}
}

func (m *Middleware) WithAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authorization token is required")
			return
		}

		claims, err := jwtx.Parse(m.jwtSecret, token)
		if err != nil {
			httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid authorization token")
			return
		}

		ctx := context.WithValue(r.Context(), claimsContextKey{}, Claims{
			UserID: claims.UserID,
			Role:   claims.Role,
		})

		next(w, r.WithContext(ctx))
	}
}

func (m *Middleware) RequireRole(requiredRole string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := ClaimsFromContext(r.Context())
		if claims.Role != requiredRole {
			httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
			return
		}

		next(w, r)
	}
}

func ClaimsFromContext(ctx context.Context) Claims {
	claims, ok := ctx.Value(claimsContextKey{}).(Claims)
	if !ok {
		return Claims{}
	}

	return claims
}

func bearerToken(header string) (string, bool) {
	if header == "" {
		return "", false
	}

	if !strings.HasPrefix(header, "Bearer ") {
		return "", false
	}

	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if token == "" {
		return "", false
	}

	return token, true
}
