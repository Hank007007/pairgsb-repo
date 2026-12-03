package broker

import (
	"sync"
)

// fakeProc is a ProcFS whose contents can be changed while a test runs.
type fakeProc struct {
	mu    sync.Mutex
	files map[string][]byte
	links map[string]string
}

func newFakeProc() *fakeProc {
	return &fakeProc{files: map[string][]byte{}, links: map[string]string{}}
}

func (f *fakeProc) add(pid int, status, exe, cgroup string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	base := "/proc/" + itoa(pid)
	f.files[base+"/status"] = []byte(status)
	f.files[base+"/uid_map"] = []byte("0 0 4294967295\n")
	f.files[base+"/gid_map"] = []byte("0 0 4294967295\n")
	f.links[base+"/exe"] = exe
	f.files[base+"/cgroup"] = []byte(cgroup + "\n")
}

func (f *fakeProc) ReadFile(name string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if data, ok := f.files[name]; ok {
		return data, nil
	}
	return nil, errNotFound(name)
}

func (f *fakeProc) ReadLink(name string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if target, ok := f.links[name]; ok {
		return target, nil
	}
	return "", errNotFound(name)
}

type notFound string

func (n notFound) Error() string { return "fake proc: no entry " + string(n) }

func errNotFound(name string) error { return notFound(name) }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
