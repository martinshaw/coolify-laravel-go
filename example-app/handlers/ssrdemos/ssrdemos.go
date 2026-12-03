package ssrdemos

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	cfg := config.From(r)
	marker, err := randomMarker()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Demos/Ssr", inertia.Props{
		"ssrEnabled": cfg.Inertia.SSR,
		"ssrURL":     cfg.Inertia.SSRURL,
		"marker":     marker,
		"renderedAt": date.Now(r).UTC().Format("2006-01-02T15:04:05.000Z07:00"),
	})
}

func randomMarker() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate ssr marker: %w", err)
	}

	return "ssr-marker-" + hex.EncodeToString(buf), nil
}
