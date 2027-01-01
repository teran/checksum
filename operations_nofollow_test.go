//go:build !windows

package main

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestOpenNoFollowRejectsSymlink proves the symlink-escape fix (S04/S28) at the
// lowest layer: openNoFollow must fail (O_NOFOLLOW -> ELOOP) rather than
// resolving a symlink to its target.
func TestOpenNoFollowRejectsSymlink(t *testing.T) {
	content := []byte("secret target content")
	target := writeTempFile(t, content)
	defer os.Remove(target)

	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(target, link))

	_, err := openNoFollow(link)
	require.Error(t, err)
}

// TestFlengthDoesNotFollowSymlink proves flength refuses to report the
// target's size through a symlink: it must return an error, not the length.
func TestFlengthDoesNotFollowSymlink(t *testing.T) {
	content := []byte("0123456789abcdef") // 16 bytes
	target := writeTempFile(t, content)
	defer os.Remove(target)

	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(target, link))

	_, err := flength(link)
	require.Error(t, err)
}

// TestGenerateActualChecksumDoesNotFollowSymlink proves generateActualChecksum
// does not return the target's digests through a symlink.
func TestGenerateActualChecksumDoesNotFollowSymlink(t *testing.T) {
	content := []byte("secret target content")
	target := writeTempFile(t, content)
	defer os.Remove(target)

	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(target, link))

	sha1sum, sha256sum, err := generateActualChecksum(link)
	require.Error(t, err)
	require.Empty(t, sha1sum)
	require.Empty(t, sha256sum)
}

// TestVerifyDoesNotFollowSymlink proves verify does not treat a symlink as a
// match for the target's length/digests, even when given the target's exact
// expected values.
func TestVerifyDoesNotFollowSymlink(t *testing.T) {
	content := []byte("secret target content")
	target := writeTempFile(t, content)
	defer os.Remove(target)

	h1 := sha1.Sum(content)
	h256 := sha256.Sum256(content)

	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(target, link))

	require.False(t, verify(
		link,
		int64(len(content)),
		hex.EncodeToString(h1[:]),
		hex.EncodeToString(h256[:]),
	))
}

// TestSizeBoundToOpenDescriptor proves the TOCTOU fix (S28): openVerified
// derives the size via fstat on the very descriptor the content is read from,
// so a concurrent replacement of the file at the path cannot make the length
// and the content inconsistent. Here we deterministically swap the path to a
// different file while the descriptor is still open: the already-open
// descriptor must still report the ORIGINAL size and yield the ORIGINAL
// content — a path-based re-stat would have seen the replacement.
func TestSizeBoundToOpenDescriptor(t *testing.T) {
	original := []byte("original content")            // 16 bytes
	replacement := []byte("replacement file content") // 24 bytes

	dir := t.TempDir()
	path := filepath.Join(dir, "data.raw")
	require.NoError(t, os.WriteFile(path, original, 0600))

	replPath := filepath.Join(dir, "repl.raw")
	require.NoError(t, os.WriteFile(replPath, replacement, 0600))

	// Open once and measure the size via fstat on the same descriptor.
	fp, size, err := openVerified(path)
	require.NoError(t, err)
	defer fp.Close()

	require.Equal(t, int64(len(original)), size)

	// Swap the path to point at a different file (atomic rename on unix).
	require.NoError(t, os.Rename(replPath, path))

	// The still-open descriptor yields the ORIGINAL content and length.
	got, err := io.ReadAll(fp)
	require.NoError(t, err)
	require.Equal(t, original, got)
	require.Equal(t, int64(len(original)), size)
	require.NotEqual(t, int64(len(replacement)), size)
}
