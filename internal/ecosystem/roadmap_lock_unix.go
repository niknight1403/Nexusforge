//go:build linux || darwin || dragonfly || freebsd || netbsd || openbsd

package ecosystem

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const roadmapLockTimeout = 2 * time.Second

// Writers share a stable lock inode in the private storage directory. Never
// unlink it: a waiting writer might already have that inode open. The kernel
// releases the flock when its descriptor is closed or the process exits.
func acquireRoadmapLock(dir string) (*os.File, error) {
	path := filepath.Join(dir, ".writer.lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		f.Close()
		return nil, errors.New("invalid roadmap lock file")
	}
	deadline := time.Now().Add(roadmapLockTimeout)
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return f, nil
		}
		if err != syscall.EWOULDBLOCK && err != syscall.EAGAIN && err != syscall.EINTR {
			f.Close()
			return nil, err
		}
		if time.Now().After(deadline) {
			f.Close()
			return nil, errors.New("roadmap writer lock timed out")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
