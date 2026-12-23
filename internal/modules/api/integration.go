package api

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/nt0xa/sonar/internal/service"
)

func (api *API) integrationMe(w http.ResponseWriter, r *http.Request) {
	c, ok := service.CallerFrom(r.Context())
	if !ok {
		api.handleError(w, r, service.Unauthorized())
		return
	}
	api.encodeJSON(w, http.StatusOK, map[string]any{
		"name":         c.UserName,
		"isAdmin":      c.IsAdmin,
		"canReadAudit": c.CanReadAuditChanges(),
		"auditEnabled": api.auditEnabled,
	})
}

func (api *API) integrationAudit(w http.ResponseWriter, r *http.Request) {
	c, ok := service.CallerFrom(r.Context())
	if !ok || !c.CanReadAuditChanges() {
		api.handleError(w, r, service.Forbiddenf("audit access required"))
		return
	}
	in, err := parseAuditQuery(r.URL.RawQuery)
	if err != nil {
		api.handleError(w, r, err)
		return
	}
	out, err := api.svc.AuditChanges(r.Context(), in)
	if err != nil {
		api.handleError(w, r, err)
		return
	}
	api.encodeJSON(w, http.StatusOK, out)
}

func parseAuditQuery(raw string) (service.AuditChangesInput, error) {
	in := service.AuditChangesInput{Limit: 50}
	q, err := url.ParseQuery(raw)
	if err != nil {
		return in, service.BadRequestf("invalid query string")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "after" && key != "limit") {
			return in, service.BadRequestf("only after and limit are accepted, once each")
		}
		n, err := strconv.ParseUint(values[0], 10, 63)
		if err != nil {
			return in, service.BadRequestf("%s must be a non-negative integer", key)
		}
		if key == "after" {
			in.After = int64(n)
		} else {
			in.Limit = int64(n)
		}
	}
	return in, in.Validate()
}
