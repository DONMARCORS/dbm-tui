package i18n_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/DONMARCORS/dbm-tui/internal/i18n"
)

func TestTranslationFallbackAndFormatting(t *testing.T) {
	i18n.SetLanguage("en")
	if got := i18n.T("No connections"); got != "No connections" {
		t.Fatalf("got %q", got)
	}
	if got := i18n.T("%d rows", 3); got != "3 rows" {
		t.Fatalf("got %q", got)
	}
}

func TestLoadExternalLocale(t *testing.T) {
	dir := t.TempDir()
	data := `{"No connections": "Aucune connexion", "%d rows": "%d lignes"}`
	if err := os.WriteFile(filepath.Join(dir, "fr.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	if errs := i18n.Load(dir); len(errs) != 0 {
		t.Fatalf("Load errors: %v", errs)
	}

	i18n.SetLanguage("fr")
	if got := i18n.T("No connections"); got != "Aucune connexion" {
		t.Fatalf("got %q", got)
	}
	if got := i18n.T("%d rows", 3); got != "3 lignes" {
		t.Fatalf("got %q", got)
	}

	// Missing key falls back to English.
	if got := i18n.T("Unknown message"); got != "Unknown message" {
		t.Fatalf("got %q", got)
	}

	i18n.SetLanguage("de")
	if i18n.Language() != "en" {
		t.Fatalf("unknown language should fall back to en, got %q", i18n.Language())
	}
	i18n.SetLanguage("en")
}

func TestDetect(t *testing.T) {
	t.Setenv("LC_ALL", "es_ES.UTF-8")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")
	if got := i18n.Detect(); got != "es" {
		t.Fatalf("Detect = %q, want es", got)
	}
}
