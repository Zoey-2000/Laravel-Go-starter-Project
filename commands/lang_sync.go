package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/console"
)

// Keys are the English texts themselves. Template literals with ${...} are skipped: their text is only known at runtime.
var translationKey = regexp.MustCompile(
	`(?:\bt\(\s*|i18nKey=\{?\s*)(?:'((?:[^'\\\n]|\\.)*)'|"((?:[^"\\\n]|\\.)*)"|` + "`((?:[^`$\\\\]|\\\\.)*)`)",
)

var jsUnescape = strings.NewReplacer(`\\`, `\`, `\'`, `'`, `\"`, `"`, "\\`", "`", `\n`, "\n", `\t`, "\t")

// sourceLocale is the language the keys are written in, so its file gets each key as its own value.
const sourceLocale = "en"

var (
	errNoLanguageFiles      = errors.New("no language files")
	errNoTranslationKey     = errors.New("no translation keys found")
	errTranslationsOutdated = errors.New("language files are out of date, run lang:sync")
)

// Language files already exist when they are written, so WriteFile keeps their permissions and ignores this mode.
const translationFileMode fs.FileMode = 0o600

// SyncTranslations makes every language file hold exactly the texts the frontend uses.
type SyncTranslations struct {
	source string
	lang   string
	check  bool
}

func (*SyncTranslations) Name() string { return "lang:sync" }
func (*SyncTranslations) Description() string {
	return "Add the texts used in the frontend to every language file, and remove the ones no longer used"
}
func (*SyncTranslations) Aliases() []string { return []string{"translate"} }

func (s *SyncTranslations) Flags(flags *flag.FlagSet) {
	flags.StringVar(&s.source, "source", "resources/js", "Directory to scan for t('...') calls")
	flags.StringVar(&s.lang, "lang", "resources/js/lang", "Directory holding the language JSON files")
	flags.BoolVar(&s.check, "check", false, "Only report changes and fail if there are any, without writing (for CI)")
}

func (s *SyncTranslations) Run(ctx context.Context, c *console.Console) error {
	used, err := usedTranslationKeys(s.source, s.lang)
	if err != nil {
		return err
	}

	// Without any keys, syncing would empty every language file, which is almost certainly a wrong --source.
	if len(used) == 0 {
		return fmt.Errorf("%w in %s", errNoTranslationKey, s.source)
	}

	files, err := filepath.Glob(filepath.Join(s.lang, "*.json"))
	if err != nil {
		return err
	}

	if len(files) == 0 {
		return fmt.Errorf("%w in %s", errNoLanguageFiles, s.lang)
	}

	var added, removed int

	for _, file := range files {
		fileAdded, fileRemoved, err := syncTranslationFile(file, used, !s.check)
		if err != nil {
			return err
		}

		reportChanges(c, filepath.Base(file), fileAdded, fileRemoved)

		added += len(fileAdded)
		removed += len(fileRemoved)
	}

	if s.check && added+removed > 0 {
		return errTranslationsOutdated
	}

	switch {
	case added == 0 && removed == 0:
		c.Success("All language files are up to date.")
	case added > 0:
		c.Successf("Added %d and removed %d translations. Translate the empty values.", added, removed)
	default:
		c.Successf("Removed %d translations.", removed)
	}

	return nil
}

// syncTranslationFile adds the used keys a file lacks and removes the ones no longer used.
// Without write, it only reports what it would change.
func syncTranslationFile(file string, used map[string]bool, write bool) ([]string, []string, error) {
	translations, err := readTranslations(file)
	if err != nil {
		return nil, nil, err
	}

	var added, removed []string

	isSource := strings.TrimSuffix(filepath.Base(file), ".json") == sourceLocale

	for _, key := range slices.Sorted(maps.Keys(used)) {
		if _, ok := translations[key]; ok {
			continue
		}

		translations[key] = ""
		if isSource {
			translations[key] = key
		}

		added = append(added, key)
	}

	for _, key := range slices.Sorted(maps.Keys(translations)) {
		if !used[key] {
			delete(translations, key)
			removed = append(removed, key)
		}
	}

	if !write || (len(added) == 0 && len(removed) == 0) {
		return added, removed, nil
	}

	return added, removed, writeTranslations(file, translations)
}

func reportChanges(c *console.Console, name string, added, removed []string) {
	if len(added) == 0 && len(removed) == 0 {
		return
	}

	c.Infof("%s: added %d, removed %d", name, len(added), len(removed))

	for _, key := range added {
		c.Linef("  + %s", key)
	}

	for _, key := range removed {
		c.Linef("  - %s", key)
	}
}

func usedTranslationKeys(source, skip string) (map[string]bool, error) {
	keys := map[string]bool{}

	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			if path == skip || entry.Name() == "node_modules" {
				return filepath.SkipDir
			}

			return nil
		}

		if ext := filepath.Ext(path); ext != ".ts" && ext != ".tsx" {
			return nil
		}

		code, err := os.ReadFile(path) //nolint:gosec // Reading files under the developer's --source directory is the command's job.
		if err != nil {
			return err
		}

		for _, match := range translationKey.FindAllSubmatch(code, -1) {
			if key := jsUnescape.Replace(string(bytes.Join(match[1:], nil))); key != "" {
				keys[key] = true
			}
		}

		return nil
	})

	return keys, err
}

func readTranslations(file string) (map[string]string, error) {
	data, err := os.ReadFile(file) //nolint:gosec // The file comes from the developer's --lang directory.
	if err != nil {
		return nil, err
	}

	translations := map[string]string{}
	if len(bytes.TrimSpace(data)) > 0 {
		err := json.Unmarshal(data, &translations)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}

	return translations, nil
}

func writeTranslations(file string, translations map[string]string) error {
	var out bytes.Buffer

	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "    ")

	// encoding/json writes map keys sorted, so the files stay stable in diffs.
	err := encoder.Encode(translations)
	if err != nil {
		return err
	}

	return os.WriteFile(file, out.Bytes(), translationFileMode)
}
