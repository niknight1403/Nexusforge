//go:build !(linux || darwin || dragonfly || freebsd || netbsd || openbsd)

package ecosystem

import (
	"errors"
	"os"
)

func acquireRoadmapLock(string) (*os.File, error) {
	return nil, errors.New("roadmap writer locking unsupported on this platform")
}
