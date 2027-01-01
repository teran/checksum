package main

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/teran/checksum/utils/concurrent"
)

func completeArgs(word string) {
	fmt.Println(strings.Join([]string{
		"--concurrency",
		"--database",
		"--datadir",
		"--pattern",
		"--progressbar",
		"--skipfailed",
		"--skipmissed",
		"--skipok",
		"--version",
	}, " "))
}

// openVerified opens filename without following symbolic links (O_NOFOLLOW on
// Unix, no reparse-point traversal on Windows) and returns the opened
// descriptor together with its size obtained via fstat on that very
// descriptor. Callers read the content from the returned descriptor, so the
// size and the content always refer to the same inode. This single
// open-then-verify step closes both the symlink-escape defect (S04/S28) and the
// TOCTOU window between a path-based stat and a later open (S28).
func openVerified(filename string) (*os.File, int64, error) {
	fp, err := openNoFollow(filename)
	if err != nil {
		return nil, 0, err
	}

	fi, err := fp.Stat() // fstat on the open descriptor, not a path stat
	if err != nil {
		fp.Close()
		return nil, 0, err
	}

	return fp, fi.Size(), nil
}

// flength returns the length of filename, derived from the same descriptor that
// was opened without following symlinks. Unlike the legacy implementation it
// returns an error instead of terminating via log.Fatal, so callers can handle
// failure (e.g. a symlink refusing to be followed).
func flength(filename string) (int64, error) {
	fp, size, err := openVerified(filename)
	if err != nil {
		return 0, err
	}

	if err := fp.Close(); err != nil {
		return 0, err
	}

	return size, nil
}

// hashFromReader computes the SHA-1 and SHA-256 digests of everything read from
// r and returns them together with the number of bytes consumed.
func hashFromReader(r io.Reader) (sha1sum string, sha256sum string, n int64, err error) {
	sha1hasher := sha1.New()
	sha256hasher := sha256.New()

	w, err := concurrent.NewConcurrentMultiWriter(context.TODO(), sha1hasher, sha256hasher)
	if err != nil {
		return "", "", 0, err
	}

	n, err = io.Copy(w, r)
	if err != nil {
		return "", "", 0, err
	}

	return hex.EncodeToString(sha1hasher.Sum(nil)), hex.EncodeToString(sha256hasher.Sum(nil)), n, nil
}

func generateActualChecksum(filename string) (sha1sum string, sha256sum string, err error) {
	fp, size, err := openVerified(filename)
	if err != nil {
		return "", "", err
	}
	defer fp.Close()

	sha1sum, sha256sum, n, err := hashFromReader(fp)
	if err != nil {
		return "", "", err
	}

	// The file changed while being read: the bytes actually read no longer
	// match the size fstat'd on the descriptor we read from.
	if n != size {
		return "", "", io.ErrShortWrite
	}

	return sha1sum, sha256sum, nil
}

// verify checks that path's actual length, SHA-1 and SHA-256 match the expected
// values. The file is opened exactly once (without following symlinks) and the
// length, SHA-1 and SHA-256 are all derived from that single descriptor, so
// there is no TOCTOU window between the size read and the content read (S28),
// and a symlink cannot be used to read through to a target (S04/S28).
func verify(path string, length int64, sha1, sha256 string) bool {
	fp, size, err := openVerified(path)
	if err != nil {
		return false
	}
	defer fp.Close()

	actSHA1, actSHA256, n, err := hashFromReader(fp)
	if err != nil {
		return false
	}

	// size and content come from the same descriptor; n is the bytes actually
	// read from it. A short/inconsistent read means the file changed mid-read.
	if n != size {
		return false
	}

	return size == length && actSHA1 == sha1 && actSHA256 == sha256
}

func printVersion() {
	fmt.Printf("checksum version: %s\n", appVersion)
	fmt.Printf("Built wih Go version: %s\n", runtime.Version())
}

func isApplicable(path string) bool {
	_, ok := db.ReadOne(path)
	if filePattern.MatchString(filepath.Ext(path)) && !ok {
		return true
	}
	return false
}
