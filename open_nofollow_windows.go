//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// openNoFollow opens filename for reading without following symbolic links or
// junction reparse points. Windows has no O_NOFOLLOW; the reliable equivalent
// is CreateFile with FILE_FLAG_OPEN_REPARSE_POINT, which returns a handle to
// the reparse point itself instead of resolving it to its target. Reading such
// a handle cannot yield the target's content, so a symlinked path fails or
// produces a digest that never matches the target — the link is not followed.
func openNoFollow(filename string) (*os.File, error) {
	p, err := windows.UTF16PtrFromString(filename)
	if err != nil {
		return nil, err
	}

	h, err := windows.CreateFile(
		p,
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT,
		0,
	)
	if err != nil {
		return nil, err
	}

	return os.NewFile(uintptr(h), filename), nil
}
