package broker

import (
	"os"
	"sync"
	"time"

	"sockcustody/internal/policy"
)

// Reloader watches a policy file and installs new revisions as they appear.
type Reloader struct {
	disp  *Dispatcher
	path  string
	poll  time.Duration
	mu    sync.Mutex
	stamp fileStamp
}

type fileStamp struct {
	mod  time.Time
	size int64
	ok   bool
}

// NewReloader returns a reloader for path polled at interval. A zero interval
// means one second.
func NewReloader(disp *Dispatcher, path string, interval time.Duration) *Reloader {
	if interval <= 0 {
		interval = time.Second
	}
	return &Reloader{disp: disp, path: path, poll: interval}
}

// Load installs the policy currently on disk and remembers its stamp.
func (r *Reloader) Load() error {
	p, stamp, err := r.read()
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.stamp = stamp
	r.mu.Unlock()
	r.disp.Install(p)
	return nil
}

// Run polls the policy file until stop is closed.
func (r *Reloader) Run(stop <-chan struct{}) {
	ticker := time.NewTicker(r.poll)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			r.Poll()
		}
	}
}

// Poll reloads the file if its stamp changed. A file that fails validation
// leaves the installed policy untouched.
func (r *Reloader) Poll() bool {
	stamp, err := statFile(r.path)
	if err != nil {
		return false
	}
	r.mu.Lock()
	unchanged := stamp == r.stamp
	r.mu.Unlock()
	if unchanged {
		return false
	}
	p, stamp, err := r.read()
	if err != nil {
		return false
	}
	r.mu.Lock()
	r.stamp = stamp
	r.mu.Unlock()
	r.disp.Install(p)
	return true
}

func (r *Reloader) read() (*policy.Policy, fileStamp, error) {
	p, err := policy.LoadFile(r.path)
	if err != nil {
		return nil, fileStamp{}, err
	}
	stamp, err := statFile(r.path)
	if err != nil {
		return nil, fileStamp{}, err
	}
	return p, stamp, nil
}

func statFile(path string) (fileStamp, error) {
	info, err := os.Stat(path)
	if err != nil {
		return fileStamp{}, err
	}
	return fileStamp{mod: info.ModTime(), size: info.Size(), ok: true}, nil
}
