package reverbdemos

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	cfg := config.From(r)
	reverb := cfg.Broadcasting.Connections["reverb"]

	return inertia.Render("Demos/Reverb", inertia.Props{
		"broadcastConnection": cfg.Broadcasting.Connection,
		"reverbURL":           reverb.URL,
		"reverbAppID":         reverb.AppID,
		"reverbKeyConfigured": reverb.Key != "",
	})
}
