package auditsvc_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nt0xa/sonar/internal/modules/api"
	"github.com/nt0xa/sonar/internal/service"
	"github.com/nt0xa/sonar/internal/service/auditsvc"
)

func TestAuditUserIntegration(t *testing.T) {
	setup(t)
	defer teardown(t)

	cfg := api.Config{AuditToken: "test-audit-reader-0000000000000001"}
	server, err := api.New(&cfg, log, nil, svc, true)
	require.NoError(t, err)
	handler := server.Handler()
	admin, err := db.UsersGetByName(t.Context(), "admin")
	require.NoError(t, err)
	request := func(method, path, body, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}

	created := request(http.MethodPost, "/users", `{"name":"audit-test","telegramId":123456789}`, *admin.APIToken)
	require.Equal(t, http.StatusCreated, created.Code)
	var user service.User
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &user))
	require.NotEmpty(t, user.APIToken)
	svc.(*auditsvc.Service).Wait()
	deleted := request(http.MethodDelete, "/users/audit-test", "", *admin.APIToken)
	require.Equal(t, http.StatusOK, deleted.Code)
	require.NotContains(t, deleted.Body.String(), "apiToken")
	svc.(*auditsvc.Service).Wait()

	res := request(http.MethodGet, "/integration/v1/audit?after=3", "", cfg.AuditToken)
	require.Equal(t, http.StatusOK, res.Code)
	var page service.AuditChangesOutput
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &page))
	require.Len(t, page.Items, 2)
	require.Equal(t, service.AuditActionCreate, page.Items[0].Action)
	require.Equal(t, service.AuditActionDelete, page.Items[1].Action)
	for _, change := range page.Items {
		require.Equal(t, "admin", change.ActorName)
		require.Equal(t, "audit-test", change.UserName)
		require.Equal(t, service.AuditSourceApi, change.Source)
	}
	for _, secret := range []string{*user.APIToken, *admin.APIToken, "123456789", "actorMetadata", "remoteIp", `"resource"`} {
		require.NotContains(t, res.Body.String(), secret)
	}
}
