package api

import (
	"errors"
	"strings"

	"github.com/nt0xa/sonar/pkg/valid"
)

type Config struct {
	Admin      string
	Port       int
	AuditToken string `koanf:"audit_token"`
}

func (c Config) Validate() valid.Problems {
	return valid.Validate(
		valid.String("admin", c.Admin, valid.Required),
		valid.String("audit_token", c.AuditToken, func(token string) error {
			if token == "" {
				return nil
			}
			if token == strings.TrimSpace(c.Admin) {
				return errors.New("must differ from the admin token")
			}
			if len(token) < 32 || strings.IndexFunc(token, func(r rune) bool {
				return r < '!' || r > '~' || r == ','
			}) >= 0 {
				return errors.New("use at least 32 printable ASCII characters without spaces or commas")
			}
			return nil
		}),
		valid.Number("port", c.Port, valid.Required, valid.Min(1), valid.Max(65535)),
	)
}
