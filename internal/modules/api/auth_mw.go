package api

import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"

	"github.com/nt0xa/sonar/internal/service"
)

func (api *API) checkAuth(next http.Handler, integration *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		token := strings.Trim(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), " ")
		if token == "" {
			api.handleError(w, r, httpError{Status: 401, Message: "Missing token"})
			return
		}

		if api.cfg.AuditToken != "" && subtle.ConstantTimeCompare([]byte(token), []byte(api.cfg.AuditToken)) == 1 {
			if _, pattern := integration.Handler(r); pattern == "" {
				api.handleError(w, r, service.Forbiddenf("audit token is read-only"))
				return
			}
			ctx := service.WithCaller(r.Context(), service.Caller{AuditReader: true, Source: service.AuditSourceApi})
			integration.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		ctx, err := api.svc.AuthContextByAPIToken(r.Context(), token)
		if err != nil {
			api.handleError(w, r, httpError{Status: 401, Message: "Invalid token"})
			return
		}

		if c, ok := service.CallerFrom(ctx); ok {
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)
			c.RemoteIP = &ip
			ctx = service.WithCaller(ctx, c)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (api *API) checkIsAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, ok := service.CallerFrom(r.Context()); !ok || !c.IsAdmin {
			api.handleError(w, r, httpError{Status: 403, Message: "Admin only"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
