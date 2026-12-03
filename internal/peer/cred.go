package peer

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Subject is the identity of a peer as seen by the broker. All ids are
// expressed in the daemon's namespace.
type Subject struct {
	Pid    int32
	Uid    uint32
	Gid    uint32
	Groups []uint32
	Exe    string
	Cgroup string
}

// ProcFS is the slice of procfs that the credential resolver needs. It is an
// interface so that callers can substitute a fixture.
type ProcFS interface {
	ReadFile(name string) ([]byte, error)
	ReadLink(name string) (string, error)
}

// maxGroups bounds how many supplementary groups are copied out of the
// process status file.
const maxGroups = 16

// Resolve builds a Subject for pid from the credentials reported for the
// connection plus the process files under /proc.
func Resolve(procs ProcFS, pid int32, uid, gid uint32) (Subject, error) {
	if procs == nil {
		procs = OSProcFS{}
	}
	if pid <= 0 {
		return Subject{}, errors.New("peer: invalid pid")
	}

	base := "/proc/" + strconv.Itoa(int(pid))
	subj := Subject{
		Pid: pid,
		Uid: uid,
		Gid: gid,
	}

	status, err := procs.ReadFile(base + "/status")
	if err != nil {
		return Subject{}, fmt.Errorf("peer: read status for %d: %w", pid, err)
	}
	subj.Groups = parseGroups(status)

	if exe, err := procs.ReadLink(base + "/exe"); err == nil {
		subj.Exe = cleanExe(exe)
	}
	if cgroup, err := readCgroup(procs, base); err == nil {
		subj.Cgroup = cgroup
	}

	return subj, nil
}

func parseGroups(status []byte) []uint32 {
	groups := make([]uint32, 0, 8)
	for _, line := range strings.Split(string(status), "\n") {
		if !strings.HasPrefix(line, "Groups:") {
			continue
		}
		fields := strings.Fields(strings.TrimPrefix(line, "Groups:"))
		for _, field := range fields {
			n, err := strconv.ParseUint(field, 10, 32)
			if err != nil {
				continue
			}
			groups = append(groups, uint32(n))
		}
		break
	}
	if len(groups) > maxGroups {
		groups = groups[:maxGroups]
	}
	return groups
}

func cleanExe(target string) string {
	const deleted = " (deleted)"
	return strings.TrimSuffix(target, deleted)
}

func readCgroup(procs ProcFS, base string) (string, error) {
	data, err := procs.ReadFile(base + "/cgroup")
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		// cgroup v2 lines look like "0::/path"; older hierarchies carry a
		// controller list before the path.
		parts := strings.SplitN(line, ":", 3)
		if len(parts) != 3 {
			continue
		}
		path := parts[2]
		if path == "" {
			continue
		}
		return path, nil
	}
	return "", errors.New("peer: no cgroup path")
}
