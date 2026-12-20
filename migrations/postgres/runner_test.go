package postgres

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"testing"
)

func TestEmbeddedMigrationsAreOrderedAndNonEmpty(t *testing.T) {
	entries, err := fs.ReadDir(migrationFiles, ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) < 2 {
		t.Fatalf("embedded migrations = %d, want at least 2", len(entries))
	}
	previous := ""
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() <= previous {
			t.Fatalf("migration files are not strictly ordered at %q", entry.Name())
		}
		previous = entry.Name()
		content, err := migrationFiles.ReadFile(entry.Name())
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		if len(content) == 0 {
			t.Errorf("migration %s is empty", entry.Name())
		}
		sum := sha256.Sum256(content)
		if hex.EncodeToString(sum[:]) == "" {
			t.Errorf("migration %s has no checksum", entry.Name())
		}
	}
}
