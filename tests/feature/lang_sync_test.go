package feature_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"app/tests"
)

func TestLangSyncAddsMissingKeysToEveryLanguage(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "js")
	lang := filepath.Join(source, "lang")

	writeFile(t, filepath.Join(source, "pages", "Home.tsx"), "const a = t('home.title'); const b = t(\"home.cta\"); const c = t(`skip.${x}`);")
	writeFile(t, filepath.Join(lang, "de.json"), `{"home": {"title": "Startseite"}, "only": {"german": "Nur Deutsch"}}`)
	writeFile(t, filepath.Join(lang, "en.json"), `{"home": {"title": "Home"}}`)

	tests.New(t).
		CommandArgs([]string{"lang:sync", "--source", source, "--lang", lang}).
		AssertSuccessful().
		AssertErrorOutputContains("Added 3 keys.")

	de := readJSON(t, filepath.Join(lang, "de.json"))
	en := readJSON(t, filepath.Join(lang, "en.json"))

	assertTranslation(t, de, "home", "title", "Startseite")
	assertTranslation(t, de, "home", "cta", "")
	assertTranslation(t, en, "home", "title", "Home")
	assertTranslation(t, en, "home", "cta", "")
	assertTranslation(t, en, "only", "german", "")

	if _, ok := en["skip"]; ok {
		t.Error("keys built at runtime should not be added")
	}
}

func TestLangSyncLeavesCompleteFilesAlone(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "lang", "de.json"), `{"a": "b"}`)

	tests.New(t).
		CommandArgs([]string{"lang:sync", "--source", dir, "--lang", filepath.Join(dir, "lang")}).
		AssertSuccessful().
		AssertErrorOutputContains("All language files are complete.")
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readJSON(t *testing.T, path string) map[string]map[string]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]map[string]string
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func assertTranslation(t *testing.T, translations map[string]map[string]string, group, key, want string) {
	t.Helper()
	got, ok := translations[group][key]
	if !ok || got != want {
		t.Errorf("%s.%s = %q (present: %v), want %q", group, key, got, ok, want)
	}
}
