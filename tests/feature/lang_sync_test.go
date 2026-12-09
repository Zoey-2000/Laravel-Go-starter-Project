package feature_test

import (
	"app/tests"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLangSyncAddsUsedTextsAndRemovesUnusedOnes(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "js")
	lang := filepath.Join(source, "lang")

	writeFile(t, filepath.Join(source, "pages", "Home.tsx"),
		"t('Welcome back.'); t(\"Note: it's saved\"); t('Don\\'t go'); t(`Hello {{name}}`); t(`skip ${x}`); t('Home');")
	writeFile(t, filepath.Join(lang, "de.json"), `{"Home": "Startseite", "Old text": "Alter Text"}`)
	writeFile(t, filepath.Join(lang, "en.json"), `{"Home": "Home page"}`)

	tests.New(t).
		CommandArgs([]string{"lang:sync", "--source", source, "--lang", lang}).
		AssertSuccessful().
		AssertErrorOutputContains("Added 8 and removed 1 translations.")

	de := readJSON(t, filepath.Join(lang, "de.json"))
	en := readJSON(t, filepath.Join(lang, "en.json"))

	assertTranslations(t, de, map[string]string{
		"Home":             "Startseite",
		"Welcome back.":    "",
		"Note: it's saved": "",
		"Don't go":         "",
		"Hello {{name}}":   "",
	})
	assertTranslations(t, en, map[string]string{
		"Home":             "Home page",
		"Welcome back.":    "Welcome back.",
		"Note: it's saved": "Note: it's saved",
		"Don't go":         "Don't go",
		"Hello {{name}}":   "Hello {{name}}",
	})
}

func TestLangSyncLeavesUpToDateFilesAlone(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "App.tsx"), "t('Save');")
	writeFile(t, filepath.Join(dir, "lang", "de.json"), `{"Save": "Speichern"}`)

	tests.New(t).
		CommandArgs([]string{"lang:sync", "--source", dir, "--lang", filepath.Join(dir, "lang")}).
		AssertSuccessful().
		AssertErrorOutputContains("All language files are up to date.")
}

func TestLangSyncCheckFailsOnOutdatedFilesWithoutChangingThem(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "App.tsx"), "t('Save'); t('Cancel');")
	writeFile(t, filepath.Join(dir, "lang", "de.json"), `{"Save": "Speichern", "Old": "Alt"}`)

	tests.New(t).
		CommandArgs([]string{"lang:sync", "--check", "--source", dir, "--lang", filepath.Join(dir, "lang")}).
		AssertFailed().
		AssertOutputContains("+ Cancel").
		AssertOutputContains("- Old").
		AssertErrorOutputContains("out of date")

	assertTranslations(t, readJSON(t, filepath.Join(dir, "lang", "de.json")), map[string]string{"Save": "Speichern", "Old": "Alt"})
}

func TestLangSyncCheckPassesOnUpToDateFiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "App.tsx"), "t('Save');")
	writeFile(t, filepath.Join(dir, "lang", "de.json"), `{"Save": "Speichern"}`)

	tests.New(t).
		CommandArgs([]string{"lang:sync", "--check", "--source", dir, "--lang", filepath.Join(dir, "lang")}).
		AssertSuccessful()
}

func TestLangSyncRefusesToEmptyFilesWhenNoTextsAreFound(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "lang", "de.json"), `{"Save": "Speichern"}`)

	tests.New(t).
		CommandArgs([]string{"lang:sync", "--source", dir, "--lang", filepath.Join(dir, "lang")}).
		AssertFailed()

	assertTranslations(t, readJSON(t, filepath.Join(dir, "lang", "de.json")), map[string]string{"Save": "Speichern"})
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path, []byte(content), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

func readJSON(t *testing.T, path string) map[string]string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var out map[string]string
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}

	return out
}

// assertTranslations checks that translations holds exactly want.
func assertTranslations(t *testing.T, translations, want map[string]string) {
	t.Helper()

	if len(translations) != len(want) {
		t.Errorf("got %d translations %v, want %d", len(translations), translations, len(want))
	}

	for key, value := range want {
		got, ok := translations[key]
		if !ok || got != value {
			t.Errorf("%q = %q (present: %v), want %q", key, got, ok, value)
		}
	}
}
