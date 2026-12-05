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

// Resolve builds a Subject for pid from the credentials the connection
// reported (uid/gid expressed in the peer's user namespace) plus the process
// files under /proc. The reported ids are translated into the daemon's user
// namespace through the pid's uid_map/gid_map before the subject is returned.
func Resolve(procs ProcFS, pid int32, uid, gid uint32) (Subject, error) {
	if procs == nil {
		procs = OSProcFS{}
	}
	if pid <= 0 {
		return Subject{}, errors.New("peer: invalid pid")
	}

	base := "/proc/" + strconv.Itoa(int(pid))
	status, err := procs.ReadFile(base + "/status")
	if err != nil {
		return Subject{}, fmt.Errorf("peer: read status for %d: %w", pid, err)
	}
	return resolveSubject(procs, base, pid, status, uid, gid)
}

// ResolveCurrent builds a Subject entirely from the process's current procfs
// state. The uid/gid are taken from the status file, so the result describes
// the process as it exists at authorization time -- after an exec, a group
// change, or pid reuse -- rather than credentials captured when the
// connection was accepted.
func ResolveCurrent(procs ProcFS, pid int32) (Subject, error) {
	if procs == nil {
		procs = OSProcFS{}
	}
	if pid <= 0 {
		return Subject{}, errors.New("peer: invalid pid")
	}

	base := "/proc/" + strconv.Itoa(int(pid))
	status, err := procs.ReadFile(base + "/status")
	if err != nil {
		return Subject{}, fmt.Errorf("peer: read status for %d: %w", pid, err)
	}
	uid, gid, err := parseStatusIDs(status)
	if err != nil {
		return Subject{}, fmt.Errorf("peer: parse status for %d: %w", pid, err)
	}
	return resolveSubject(procs, base, pid, status, uid, gid)
}

// resolveSubject translates peer-namespace ids into the daemon's namespace
// and fills in the complete group list, executable and cgroup from procfs.
func resolveSubject(procs ProcFS, base string, pid int32, status []byte, uid, gid uint32) (Subject, error) {
	uidMap, err := readIDMap(procs, base+"/uid_map")
	if err != nil {
		return Subject{}, fmt.Errorf("peer: read uid_map for %d: %w", pid, err)
	}
	gidMap, err := readIDMap(procs, base+"/gid_map")
	if err != nil {
		return Subject{}, fmt.Errorf("peer: read gid_map for %d: %w", pid, err)
	}

	subj := Subject{Pid: pid}
	if subj.Uid, err = mapID(uidMap, uid); err != nil {
		return Subject{}, fmt.Errorf("peer: uid %d unusable for pid %d: %w", uid, pid, err)
	}
	if subj.Gid, err = mapID(gidMap, gid); err != nil {
		return Subject{}, fmt.Errorf("peer: gid %d unusable for pid %d: %w", gid, pid, err)
	}

	groups := parseGroups(status)
	subj.Groups = make([]uint32, 0, len(groups))
	for _, group := range groups {
		mapped, err := mapID(gidMap, group)
		if err != nil {
			return Subject{}, fmt.Errorf("peer: supplementary gid %d unusable for pid %d: %w", group, pid, err)
		}
		subj.Groups = append(subj.Groups, mapped)
	}

	if exe, err := procs.ReadLink(base + "/exe"); err == nil {
		subj.Exe = cleanExe(exe)
	}
	if cgroup, err := readCgroup(procs, base); err == nil {
		subj.Cgroup = cgroup
	}

	return subj, nil
}

// idMapLine is one line of a uid_map/gid_map file: a range of ids inside the
// peer namespace translated to a range of ids outside it.
type idMapLine struct {
	inside  uint32
	outside uint32
	count   uint64
}

func readIDMap(procs ProcFS, name string) ([]idMapLine, error) {
	data, err := procs.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var lines []idMapLine
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 3 {
			return nil, fmt.Errorf("malformed mapping line %q", line)
		}
		inside, err := strconv.ParseUint(fields[0], 10, 32)
		if err != nil {
			return nil, fmt.Errorf("malformed mapping line %q", line)
		}
		outside, err := strconv.ParseUint(fields[1], 10, 32)
		if err != nil {
			return nil, fmt.Errorf("malformed mapping line %q", line)
		}
		count, err := strconv.ParseUint(fields[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("malformed mapping line %q", line)
		}
		lines = append(lines, idMapLine{inside: uint32(inside), outside: uint32(outside), count: count})
	}
	if len(lines) == 0 {
		return nil, errors.New("empty id map")
	}
	return lines, nil
}

// mapID translates an id expressed in the peer namespace through its id map.
// The first mapping line whose range covers the id is used. An id covered by
// no line has no host meaning and is an error; it is never mapped to host
// uid/gid 0 by default.
func mapID(lines []idMapLine, id uint32) (uint32, error) {
	for _, line := range lines {
		if uint64(id) < uint64(line.inside) || uint64(id)-uint64(line.inside) >= line.count {
			continue
		}
		mapped := uint64(line.outside) + (uint64(id) - uint64(line.inside))
		if mapped > 0xffffffff {
			return 0, fmt.Errorf("id %d maps outside the host id space", id)
		}
		return uint32(mapped), nil
	}
	return 0, fmt.Errorf("id %d has no mapping", id)
}

// parseStatusIDs extracts the real uid and gid from the Uid:/Gid: lines of
// a /proc/<pid>/status file.
func parseStatusIDs(status []byte) (uid, gid uint32, err error) {
	var haveUid, haveGid bool
	for _, line := range strings.Split(string(status), "\n") {
		switch {
		case strings.HasPrefix(line, "Uid:"):
			fields := strings.Fields(strings.TrimPrefix(line, "Uid:"))
			if len(fields) == 0 {
				return 0, 0, errors.New("status Uid line is empty")
			}
			value, parseErr := strconv.ParseUint(fields[0], 10, 32)
			if parseErr != nil {
				return 0, 0, fmt.Errorf("bad Uid line: %w", parseErr)
			}
			uid, haveUid = uint32(value), true
		case strings.HasPrefix(line, "Gid:"):
			fields := strings.Fields(strings.TrimPrefix(line, "Gid:"))
			if len(fields) == 0 {
				return 0, 0, errors.New("status Gid line is empty")
			}
			value, parseErr := strconv.ParseUint(fields[0], 10, 32)
			if parseErr != nil {
				return 0, 0, fmt.Errorf("bad Gid line: %w", parseErr)
			}
			gid, haveGid = uint32(value), true
		}
	}
	if !haveUid || !haveGid {
		return 0, 0, errors.New("status lacks Uid/Gid lines")
	}
	return uid, gid, nil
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
