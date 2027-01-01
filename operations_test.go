package main

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	database "github.com/teran/checksum/database/legacy"
)

// captureStdout redirects os.Stdout to a pipe while fn runs and returns
// everything written to stdout as a string.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w

	defer func() { os.Stdout = old }()

	fn()

	require.NoError(t, w.Close())
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	require.NoError(t, r.Close())

	return string(out)
}

// writeTempFile creates a temp file containing content and returns its path.
func writeTempFile(t *testing.T, content []byte) string {
	t.Helper()

	f, err := os.CreateTemp("", "checksum-test-*")
	require.NoError(t, err)

	_, err = f.Write(content)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	return f.Name()
}

func TestCompleteArgs(t *testing.T) {
	out := captureStdout(t, func() {
		completeArgs("--con")
	})

	for _, want := range []string{
		"--concurrency",
		"--database",
		"--datadir",
		"--pattern",
		"--progressbar",
		"--skipfailed",
		"--skipmissed",
		"--skipok",
		"--version",
	} {
		require.Contains(t, out, want)
	}
}

func TestFlength(t *testing.T) {
	content := []byte("0123456789abcdef") // 16 bytes
	path := writeTempFile(t, content)
	defer os.Remove(path)

	length, err := flength(path)
	require.NoError(t, err)
	require.Equal(t, int64(len(content)), length)
}

func TestFlengthNonExistent(t *testing.T) {
	_, err := flength("/nonexistent/path/to/file.raw")
	require.Error(t, err)
}

func TestGenerateActualChecksum(t *testing.T) {
	content := []byte("the quick brown fox jumps over the lazy dog")

	path := writeTempFile(t, content)
	defer os.Remove(path)

	sha1sum, sha256sum, err := generateActualChecksum(path)
	require.NoError(t, err)

	h1 := sha1.Sum(content)
	h256 := sha256.Sum256(content)
	require.Equal(t, hex.EncodeToString(h1[:]), sha1sum)
	require.Equal(t, hex.EncodeToString(h256[:]), sha256sum)
}

func TestGenerateActualChecksumNonExistent(t *testing.T) {
	_, _, err := generateActualChecksum("/nonexistent/path/to/file.raw")
	require.Error(t, err)
}

func TestGenerateActualChecksumUnreadable(t *testing.T) {
	// os.Stat succeeds but os.Open fails on an unreadable file, exercising the
	// open-error branch of generateActualChecksum.
	content := []byte("unreadable content")
	path := writeTempFile(t, content)
	defer os.Remove(path)

	require.NoError(t, os.Chmod(path, 0000))

	_, _, err := generateActualChecksum(path)
	require.Error(t, err)
}

func TestVerify(t *testing.T) {
	content := []byte("verify me please")
	path := writeTempFile(t, content)
	defer os.Remove(path)

	h1 := sha1.Sum(content)
	h256 := sha256.Sum256(content)

	length := int64(len(content))
	sha1hex := hex.EncodeToString(h1[:])
	sha256hex := hex.EncodeToString(h256[:])

	// All correct -> true.
	require.True(t, verify(path, length, sha1hex, sha256hex))

	// Wrong length -> false.
	require.False(t, verify(path, length+1, sha1hex, sha256hex))
	require.False(t, verify(path, length-1, sha1hex, sha256hex))

	// Wrong SHA1 -> false.
	require.False(t, verify(path, length, "0000000000000000000000000000000000000000", sha256hex))

	// Wrong SHA256 -> false.
	require.False(t, verify(path, length, sha1hex, "0000000000000000000000000000000000000000000000000000000000000000"))
}

func TestVerifyNonExistent(t *testing.T) {
	require.False(t, verify("/nonexistent/path/to/file.raw", 0, "", ""))
}

func TestPrintVersion(t *testing.T) {
	old := appVersion
	appVersion = "v9.9.9-test"
	defer func() { appVersion = old }()

	out := captureStdout(t, func() {
		printVersion()
	})

	require.Contains(t, out, "checksum version: v9.9.9-test")
	require.Contains(t, out, "Built wih Go version:")
}

func TestIsApplicable(t *testing.T) {
	oldDB := db
	oldPattern := filePattern
	defer func() {
		db = oldDB
		filePattern = oldPattern
	}()

	db = &database.Database{
		Schema: database.Schema{
			Data: map[string]*database.DataObject{
				"existing.raw": {Length: 1},
			},
		},
	}
	filePattern = regexp.MustCompile(defaultRawFilePattern)

	// New file with matching extension -> applicable.
	require.True(t, isApplicable("/some/dir/newfile.raw"))

	// File already present in DB -> not applicable even with matching extension.
	require.False(t, isApplicable("existing.raw"))

	// Matching extension but case sensitivity of regexp: default pattern is
	// lowercase-only, so an uppercase extension must NOT match.
	require.False(t, isApplicable("/some/dir/UPPER.RAW"))

	// Non-matching extension -> not applicable.
	require.False(t, isApplicable("/some/dir/notes.txt"))
	require.False(t, isApplicable("/some/dir/image.jpg"))
}
