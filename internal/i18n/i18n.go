// Package i18n provides lightweight, gettext-style translations. The English
// source string is the key, so untranslated messages fall back to English.
// External locale files let users add languages without rebuilding dbm.
package i18n

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	mu       sync.RWMutex
	language = "en"
	catalogs = make(map[string]map[string]string)
)

// T translates message into the active language and formats it with args.
// Missing translations return the original English message.
func T(message string, args ...any) string {
	mu.RLock()
	translation, ok := catalogs[language][message]
	mu.RUnlock()
	if !ok || translation == "" {
		translation = message
	}
	if len(args) > 0 {
		return fmt.Sprintf(translation, args...)
	}
	return translation
}

// SetLanguage selects the active language. Unknown languages fall back to English.
func SetLanguage(lang string) {
	if lang == "" {
		lang = "en"
	}
	mu.Lock()
	if _, ok := catalogs[lang]; ok || lang == "en" {
		language = lang
	} else {
		language = "en"
	}
	mu.Unlock()
}

// Language returns the active language code.
func Language() string {
	mu.RLock()
	defer mu.RUnlock()
	return language
}

// Load reads locale JSON files from dir. Each file name (without extension)
// is a language code and its content maps English messages to translations.
// A missing directory is not an error.
func Load(dir string) []error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var errs []error
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			continue
		}
		lang := strings.ToLower(strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())))
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		messages := make(map[string]string)
		if err := json.Unmarshal(data, &messages); err != nil {
			errs = append(errs, fmt.Errorf("locale %s: %w", entry.Name(), err))
			continue
		}
		mu.Lock()
		catalogs[lang] = messages
		mu.Unlock()
	}
	return errs
}

// Detect guesses a language code from the environment (LC_ALL, LC_MESSAGES,
// LANG). It returns "en" when nothing suitable is found.
func Detect() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		value := os.Getenv(name)
		if value == "" || value == "C" || value == "POSIX" {
			continue
		}
		value = strings.ToLower(value)
		if i := strings.IndexAny(value, "._@"); i > 0 {
			value = value[:i]
		}
		if len(value) >= 2 {
			return value[:2]
		}
	}
	return "en"
}
