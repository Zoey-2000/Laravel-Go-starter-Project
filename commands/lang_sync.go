package commands

import (
	"bytes"
	"context"
	"encoding/json"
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

// Template literals with ${...} are skipped: their keys are only known at runtime.
var translationKey = regexp.MustCompile(`(?:\bt\(\s*|i18nKey=\{?\s*)(?:'([^'\s]+)'|"([^"\s]+)"|` + "`([^`$\\s]+)`)")

// SyncTranslations adds missing translation keys to every language file.
type SyncTranslations struct {
	source string
	lang   string
}

func (*SyncTranslations) Name() string { return "lang:sync" }
func (*SyncTranslations) Description() string {
	return "Add translation keys used in the frontend, or present in another language, to every language file"
}
func (*SyncTranslations) Aliases() []string { return []string{"translate"} }

func (s *SyncTranslations) Flags(flags *flag.FlagSet) {
	flags.StringVar(&s.source, "source", "resources/js", "Directory to scan for t('...') calls")
	flags.StringVar(&s.lang, "lang", "resources/js/lang", "Directory holding the language JSON files")
}

func (s *SyncTranslations) Run(ctx context.Context, c *console.Console) error {
	used, err := usedTranslationKeys(s.source, s.lang)
	if err != nil {
		return err
	}

	files, err := filepath.Glob(filepath.Join(s.lang, "*.json"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no language files in %s", s.lang)
	}

	languages := make(map[string]map[string]any, len(files))
	keys := used
	for _, file := range files {
		translations, err := readTranslations(file)
		if err != nil {
			return err
		}
		languages[file] = translations
		flattenKeys("", translations, keys)
	}

	added := 0
	for _, file := range files {
		var missing []string
		for _, key := range slices.Sorted(maps.Keys(keys)) {
			if setMissing(languages[file], strings.Split(key, ".")) {
				missing = append(missing, key)
			} else if !hasKey(languages[file], strings.Split(key, ".")) {
				c.Warnf("%s: %q conflicts with an existing key, skipped.", filepath.Base(file), key)
			}
		}

		if len(missing) == 0 {
			continue
		}
		if err := writeTranslations(file, languages[file]); err != nil {
			return err
		}

		added += len(missing)
		c.Infof("%s: added %d keys", filepath.Base(file), len(missing))
		for _, key := range missing {
			c.Linef("  %s", key)
		}
	}

	if added == 0 {
		c.Success("All language files are complete.")
	} else {
		c.Successf("Added %d keys. Fill in their empty values.", added)
	}

	return nil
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

		code, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, match := range translationKey.FindAllSubmatch(code, -1) {
			keys[string(bytes.Join(match[1:], nil))] = true
		}

		return nil
	})

	return keys, err
}

func readTranslations(file string) (map[string]any, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	translations := map[string]any{}
	if len(bytes.TrimSpace(data)) > 0 {
		if err := json.Unmarshal(data, &translations); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}

	return translations, nil
}

func writeTranslations(file string, translations map[string]any) error {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "    ")
	if err := encoder.Encode(translations); err != nil {
		return err
	}

	return os.WriteFile(file, out.Bytes(), 0o644)
}

func flattenKeys(prefix string, translations map[string]any, keys map[string]bool) {
	for name, value := range translations {
		if nested, ok := value.(map[string]any); ok {
			flattenKeys(prefix+name+".", nested, keys)
		} else {
			keys[prefix+name] = true
		}
	}
}

// setMissing adds an empty translation at path and reports whether it did.
// It adds nothing when the key exists, or when a text value sits where a group should be.
func setMissing(translations map[string]any, path []string) bool {
	value, ok := translations[path[0]]
	if len(path) == 1 {
		if ok {
			return false
		}
		translations[path[0]] = ""
		return true
	}

	if !ok {
		value = map[string]any{}
		translations[path[0]] = value
	}
	nested, isGroup := value.(map[string]any)
	if !isGroup {
		return false
	}

	return setMissing(nested, path[1:])
}

func hasKey(translations map[string]any, path []string) bool {
	value, ok := translations[path[0]]
	if !ok || len(path) == 1 {
		return ok && len(path) == 1
	}
	nested, isGroup := value.(map[string]any)

	return isGroup && hasKey(nested, path[1:])
}
