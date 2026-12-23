package api_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/nt0xa/sonar/internal/modules/api"
	"github.com/nt0xa/sonar/internal/service"
	service_mock "github.com/nt0xa/sonar/internal/service/mock"
)

const auditToken = "test-audit-reader-0000000000000001"

func TestIntegrationAccess(t *testing.T) {
	svc := &service_mock.ServerService{}
	registerAuth(svc)
	server, err := api.New(&api.Config{Admin: AdminToken, AuditToken: auditToken}, slog.Default(), nil, svc, true)
	require.NoError(t, err)
	handler := server.Handler()

	for _, tc := range []struct {
		method, path, token string
		status              int
		want                string
	}{
		{"GET", "/integration/v1/me", "", 401, ""},
		{"GET", "/integration/v1/audit", "invalid", 401, ""},
		{"GET", "/integration/v1/me", User1Token, 200, `{"name":"user1","isAdmin":false,"canReadAudit":false,"auditEnabled":true}`},
		{"GET", "/integration/v1/me", AdminToken, 200, `{"name":"admin","isAdmin":true,"canReadAudit":true,"auditEnabled":true}`},
		{"GET", "/integration/v1/me", auditToken, 200, `{"name":"","isAdmin":false,"canReadAudit":true,"auditEnabled":true}`},
		{"GET", "/integration/v1/audit", User1Token, 403, ""},
		{"GET", "/profile", auditToken, 403, ""},
		{"GET", "/audit-records", auditToken, 403, ""},
		{"GET", "/users", auditToken, 403, ""},
		{"POST", "/users", auditToken, 403, ""},
		{"DELETE", "/users/alice", auditToken, 403, ""},
		{"POST", "/integration/v1/audit", auditToken, 403, ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			require.Equal(t, tc.status, w.Code)
			require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
			if tc.want != "" {
				require.JSONEq(t, tc.want, w.Body.String())
			} else {
				require.Contains(t, w.Body.String(), `"message"`)
			}
		})
	}
}

func TestIntegrationAudit(t *testing.T) {
	svc := &service_mock.ServerService{}
	registerAuth(svc)
	server, err := api.New(&api.Config{AuditToken: auditToken}, slog.Default(), nil, svc, false)
	require.NoError(t, err)
	handler := server.Handler()
	get := func(query, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/integration/v1/audit"+query, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}
	for _, query := range []string{"?after=-1", "?after=", "?after=9223372036854775808", "?after=1&after=2", "?limit=0", "?limit=201", "?limit=x", "?unknown=2", "?after=%zz"} {
		require.Equal(t, 400, get(query, auditToken).Code, query)
	}
	isReader := mock.MatchedBy(func(ctx context.Context) bool {
		c, ok := service.CallerFrom(ctx)
		return ok && c.AuditReader && !c.IsAdmin
	})
	svc.On("AuditChanges", isReader, service.AuditChangesInput{Limit: 50}).
		Return(&service.AuditChangesOutput{Items: []service.AuditChange{}}, nil).Once()
	w := get("", auditToken)
	require.Equal(t, 200, w.Code)
	require.JSONEq(t, `{"items":[],"nextAfter":"0","hasMore":false}`, w.Body.String())

	const id = 9007199254740993
	svc.On("AuditChanges", mock.Anything, service.AuditChangesInput{After: id - 1, Limit: 1}).
		Return(&service.AuditChangesOutput{
			Items: []service.AuditChange{{
				ID: id, UUID: "6f5ff6bb-c4f3-453f-9c1f-d7c14597e65f", CreatedAt: *mustTime(t, "2026-01-02T09:30:00Z"),
				Action: service.AuditActionDelete, ResourceType: service.AuditResourceTypeUser,
				Source: service.AuditSourceTelegram, ActorName: "admin",
			}}, NextAfter: id, HasMore: true,
		}, nil).Once()
	w = get("?after=9007199254740992&limit=1", AdminToken)
	require.Equal(t, 200, w.Code)
	require.JSONEq(t, `{"items":[{"id":"9007199254740993","uuid":"6f5ff6bb-c4f3-453f-9c1f-d7c14597e65f","createdAt":"2026-01-02T09:30:00Z","action":"delete","resourceType":"user","source":"telegram","actorName":"admin"}],"nextAfter":"9007199254740993","hasMore":true}`, w.Body.String())
	svc.AssertExpectations(t)
}

func TestAuditTokenValidation(t *testing.T) {
	cfg := api.Config{Admin: auditToken, Port: 31337}
	require.Empty(t, cfg.Validate())
	for _, invalid := range []string{"short", auditToken, auditToken + " x", auditToken + ",", auditToken + "я"} {
		cfg.AuditToken = invalid
		require.Contains(t, cfg.Validate(), "audit_token")
	}
}
