package main

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	database "github.com/teran/checksum/database/legacy"
)

// resetCounters zeroes the package-level counters so each main() invocation's
// summary block can be asserted independently.
func resetCounters() {
	cntAdded = 0
	cntDeleted = 0
	cntFailed = 0
	cntMissed = 0
	cntPassed = 0
}

// buildDbFile creates a fresh legacy database file at path and returns it.
func buildDbFile(t *testing.T, path string) *database.Database {
	t.Helper()

	d, err := database.NewDatabase(path)
	require.NoError(t, err)
	return d
}

func TestMainComplete(t *testing.T) {
	setArgs(t, []string{"checksum", "--complete", "--database", "/tmp/completion.db"})

	out := captureStdout(t, func() {
		main()
	})

	// --complete short-circuits into the shell-completion listing.
	require.Contains(t, out, "--concurrency")
	require.Contains(t, out, "--database")
}

func TestMainVerificationOk(t *testing.T) {
	content := []byte("some real file content for verification")
	dataFile := writeTempFile(t, content)
	defer os.Remove(dataFile)

	h1 := sha1.Sum(content)
	h256 := sha256.Sum256(content)

	dbPath := filepath.Join(t.TempDir(), "db.json")
	d := buildDbFile(t, dbPath)
	_, ok := d.WriteOne(dataFile, &database.DataObject{
		Length:   int64(len(content)),
		SHA1:     hex.EncodeToString(h1[:]),
		SHA256:   hex.EncodeToString(h256[:]),
		Modified: time.Now().UTC(),
	})
	require.True(t, ok)
	require.NoError(t, d.Commit())

	resetCounters()
	setArgs(t, []string{"checksum", "--database", dbPath})

	out := captureStdout(t, func() {
		main()
	})

	require.Contains(t, out, "[ OK ]")
	require.Contains(t, out, dataFile)
	require.Contains(t, out, "Passed: 1")
	require.Contains(t, out, "data directory is not specified")
}

func TestMainVerificationFail(t *testing.T) {
	content := []byte("file whose recorded hash is wrong")
	dataFile := writeTempFile(t, content)
	defer os.Remove(dataFile)

	dbPath := filepath.Join(t.TempDir(), "db.json")
	d := buildDbFile(t, dbPath)
	_, ok := d.WriteOne(dataFile, &database.DataObject{
		Length:   int64(len(content)),
		SHA1:     "0000000000000000000000000000000000000000",
		SHA256:   "0000000000000000000000000000000000000000000000000000000000000000",
		Modified: time.Now().UTC(),
	})
	require.True(t, ok)
	require.NoError(t, d.Commit())

	resetCounters()
	setArgs(t, []string{"checksum", "--database", dbPath})

	out := captureStdout(t, func() {
		main()
	})

	require.Contains(t, out, "[FAIL]")
	require.Contains(t, out, "Failed: 1")
}

func TestMainVerificationMissed(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "db.json")
	d := buildDbFile(t, dbPath)
	_, ok := d.WriteOne("/nonexistent/missing/file.raw", &database.DataObject{
		Length:   10,
		SHA1:     "a",
		SHA256:   "b",
		Modified: time.Now().UTC(),
	})
	require.True(t, ok)
	require.NoError(t, d.Commit())

	resetCounters()
	setArgs(t, []string{"checksum", "--database", dbPath})

	out := captureStdout(t, func() {
		main()
	})

	require.Contains(t, out, "[MISS]")
	require.Contains(t, out, "Missed: 1")
}

func TestMainDataDirScan(t *testing.T) {
	content := []byte("brand new raw file")
	dataDir := t.TempDir()
	dataFile := filepath.Join(dataDir, "photo.raw")
	require.NoError(t, os.WriteFile(dataFile, content, 0644))

	dbPath := filepath.Join(t.TempDir(), "db.json")
	buildDbFile(t, dbPath)

	resetCounters()
	setArgs(t, []string{"checksum", "--database", dbPath, "--datadir", dataDir})

	out := captureStdout(t, func() {
		main()
	})

	require.Contains(t, out, "[CALCULATED]")
	require.Contains(t, out, dataFile)
	require.Contains(t, out, "Added: 1")

	// The discovered file must now be recorded in the database.
	_, ok := db.ReadOne(dataFile)
	require.True(t, ok)
}

func TestMainDeleteMissed(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "db.json")
	d := buildDbFile(t, dbPath)
	_, ok := d.WriteOne("/gone/missing/file.raw", &database.DataObject{
		Length:   10,
		SHA1:     "a",
		SHA256:   "b",
		Modified: time.Now().UTC(),
	})
	require.True(t, ok)
	require.NoError(t, d.Commit())

	resetCounters()
	setArgs(t, []string{"checksum", "--database", dbPath, "--delete-missed"})

	out := captureStdout(t, func() {
		main()
	})

	require.Contains(t, out, "[MISS]")
	require.Contains(t, out, "[NOTE]")
	require.Contains(t, out, "Missed: 1")
	require.Contains(t, out, "Deleted: 1")

	// The missed entry must have been removed from the database.
	_, ok = db.ReadOne("/gone/missing/file.raw")
	require.False(t, ok)
}

func TestMainRecomputeLength(t *testing.T) {
	// Stored entry has Length==0 but correct hashes; main() must recompute the
	// length, mark the entry changed and persist it.
	content := []byte("recompute the length of this file")
	dataFile := writeTempFile(t, content)
	defer os.Remove(dataFile)

	h1 := sha1.Sum(content)
	h256 := sha256.Sum256(content)

	dbPath := filepath.Join(t.TempDir(), "db.json")
	d := buildDbFile(t, dbPath)
	_, ok := d.WriteOne(dataFile, &database.DataObject{
		Length:   0,
		SHA1:     hex.EncodeToString(h1[:]),
		SHA256:   hex.EncodeToString(h256[:]),
		Modified: time.Now().UTC(),
	})
	require.True(t, ok)
	require.NoError(t, d.Commit())

	resetCounters()
	setArgs(t, []string{"checksum", "--database", dbPath})

	out := captureStdout(t, func() {
		main()
	})

	require.Contains(t, out, "[ OK ]")
	require.Contains(t, out, "Passed: 1")

	// Length must have been recomputed and persisted.
	stored, ok := db.ReadOne(dataFile)
	require.True(t, ok)
	require.Equal(t, int64(len(content)), stored.Length)
}

func TestMainRecomputeChecksums(t *testing.T) {
	// Stored entry has correct Length but empty hashes; main() must compute and
	// persist the SHA1/SHA256.
	content := []byte("compute my checksums please")
	dataFile := writeTempFile(t, content)
	defer os.Remove(dataFile)

	h1 := sha1.Sum(content)
	h256 := sha256.Sum256(content)

	dbPath := filepath.Join(t.TempDir(), "db.json")
	d := buildDbFile(t, dbPath)
	_, ok := d.WriteOne(dataFile, &database.DataObject{
		Length:   int64(len(content)),
		SHA1:     "",
		SHA256:   "",
		Modified: time.Now().UTC(),
	})
	require.True(t, ok)
	require.NoError(t, d.Commit())

	resetCounters()
	setArgs(t, []string{"checksum", "--database", dbPath})

	out := captureStdout(t, func() {
		main()
	})

	require.Contains(t, out, "[ OK ]")
	require.Contains(t, out, "Passed: 1")

	stored, ok := db.ReadOne(dataFile)
	require.True(t, ok)
	require.Equal(t, hex.EncodeToString(h1[:]), stored.SHA1)
	require.Equal(t, hex.EncodeToString(h256[:]), stored.SHA256)
}

func TestMainProgressbar(t *testing.T) {
	content := []byte("progress bar verification run")
	dataFile := writeTempFile(t, content)
	defer os.Remove(dataFile)

	h1 := sha1.Sum(content)
	h256 := sha256.Sum256(content)

	dbPath := filepath.Join(t.TempDir(), "db.json")
	d := buildDbFile(t, dbPath)
	_, ok := d.WriteOne(dataFile, &database.DataObject{
		Length:   int64(len(content)),
		SHA1:     hex.EncodeToString(h1[:]),
		SHA256:   hex.EncodeToString(h256[:]),
		Modified: time.Now().UTC(),
	})
	require.True(t, ok)
	require.NoError(t, d.Commit())

	resetCounters()
	setArgs(t, []string{"checksum", "--database", dbPath, "--progressbar"})

	out := captureStdout(t, func() {
		main()
	})

	require.Contains(t, out, "Passed: 1")
}
