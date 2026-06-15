package projectapi

import (
	"net/http"

	"github.com/xiongQvQ/LogDash/internal/ingest"
	"github.com/xiongQvQ/LogDash/internal/model"
	"github.com/xiongQvQ/LogDash/internal/store"
)

// AuthMiddleware validates the X-Logdash-Token header or ?token= query parameter
// and injects the project into the request context.
func AuthMiddleware(s *store.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get("X-Logdash-Token")
			if token == "" {
				token = r.URL.Query().Get("token")
			}
			if token == "" {
				http.Error(w, `{"error":"authentication required"}`, http.StatusUnauthorized)
				return
			}

			project, err := s.GetProjectByAPIKey(r.Context(), token)
			if err != nil {
				http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
				return
			}
			if project == nil {
				http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
				return
			}

			r = ingest.SetProjectInContext(r, project)
			next.ServeHTTP(w, r)
		})
	}
}

// AdminAuthMiddleware validates a bearer token for UI routes.
func AdminAuthMiddleware(adminToken string) func(http.Handler) http.Handler {
	if adminToken == "" {
		// No admin token configured, skip auth
		return func(next http.Handler) http.Handler { return next }
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get("Authorization")
			if len(token) < 8 || token[:7] != "Bearer " {
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, `{"error":"authentication required"}`, http.StatusUnauthorized)
				return
			}
			if token[7:] != adminToken {
				http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Ensure model is used (for clarity that we depend on it)
var _ = (*model.Project)(nil)
