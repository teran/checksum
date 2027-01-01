//go:build !windows

package main

import (
	"os"
	"syscall"
)

// openNoFollow opens filename for reading without following symbolic links.
// On Unix this is implemented with O_NOFOLLOW, which the kernel enforces at
// open time: if the final path component is a symbolic link, open fails (ELOOP)
// instead of resolving it. Returning the *os.File bound to the opened
// descriptor lets callers obtain the size via fstat and read the content from
// the very same descriptor, closing both the symlink-escape (S04/S28) and the
// TOCTOU (S28) windows.
func openNoFollow(filename string) (*os.File, error) {
	return os.OpenFile(filename, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
}
