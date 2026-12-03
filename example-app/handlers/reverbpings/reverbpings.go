package reverbpings

import (
	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
)

type PingForm struct {
	Message string `json:"message"`
}

func (f *PingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Message, rule.Required, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PingForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.DemoPing{
		Message: form.Message,
		SentAt:  date.Now(r).UTC().Format("2006-01-02T15:04:05.000Z07:00"),
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ping broadcast dispatched (queue delivers it to Reverb).")

	return web.Redirect("/demos/reverb")
}
