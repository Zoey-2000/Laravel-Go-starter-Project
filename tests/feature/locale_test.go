package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestPagesShareTheDefaultLocale(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertProp("locale", "de").AssertProp("supportedLocales", []string{"de", "en"})
}

func TestUsersCanSwitchTheirLocale(t *testing.T) {
	client := tests.New(t)

	client.From("/").Put("/locale", url.Values{"locale": {"en"}}).
		AssertRedirect("/").
		AssertSessionHas("locale", "en").
		AssertProp("locale", "en")
}

func TestOnlySupportedLocalesCanBeChosen(t *testing.T) {
	client := tests.New(t)

	client.From("/").Put("/locale", url.Values{"locale": {"fr"}}).
		AssertRedirectBackWithErrors("locale").
		AssertSessionMissing("locale")
}
