// Package docs serves the gateway's public API reference: a self-hosted
// Swagger UI (internal/docs/static, vendored from swagger-ui-dist@5.32.11
// — not CDN-loaded, so a Railway deployment on a restricted network, or a
// CDN outage, doesn't take the docs down with it) plus the OpenAPI spec.
// The spec itself isn't duplicated here — oapi-codegen.yaml already has
// `embedded-spec: true`, so generated/openapi/api.gen.go's GetSwagger()
// carries the exact same spec oapi-codegen generated the handlers from;
// this package just serves it.
package docs

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/labstack/echo/v4"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
)

//go:embed static
var staticFS embed.FS

// Register mounts /openapi.json (the embedded spec) and /docs (Swagger
// UI) — call only when the gateway's ENABLE_API_DOCS config is true.
func Register(e *echo.Echo) {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic("docs: embedded static assets missing: " + err.Error())
	}
	fileServer := http.FileServer(http.FS(sub))

	e.GET("/openapi.json", func(c echo.Context) error {
		spec, err := generated.GetSpecJSON()
		if err != nil {
			return err
		}
		return c.Blob(http.StatusOK, "application/json", spec)
	})
	e.GET("/docs", func(c echo.Context) error {
		return c.Redirect(http.StatusMovedPermanently, "/docs/")
	})
	e.GET("/docs/*", echo.WrapHandler(http.StripPrefix("/docs", fileServer)))
}
