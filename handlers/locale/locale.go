package locale

import (
	"slices"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const Default = "de"

// Supported must match the translation files in resources/js/lang.
var Supported = []string{"de", "en"}

type UpdateLocale struct {
	Locale string `json:"locale"`
}

func (f *UpdateLocale) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Locale, rule.Required, rule.In(Supported...)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateLocale]()
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Put("locale", form.Locale)

	return web.Back()
}

func Current(r *web.Request) string {
	locale, ok := r.Session().Value[string]("locale")
	if !ok || !slices.Contains(Supported, locale) {
		return Default
	}

	return locale
}
