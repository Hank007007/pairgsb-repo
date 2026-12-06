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

	uidMap, err := readIDMap(procs, base+"/uid_map")
	if err != nil {
		return Subject{}, err
	}
	gidMap, err := readIDMap(procs, base+"/gid_map")
	if err != nil {
		return Subject{}, err
	}

	mappedUid, ok := translateID(uidMap, uid)
	if !ok {
		return Subject{}, fmt.Errorf("peer: uid %d of pid %d has no host mapping", uid, pid)
	}
	mappedGid, ok := translateID(gidMap, gid)
	if !ok {
		return Subject{}, fmt.Errorf("peer: gid %d of pid %d has no host mapping", gid, pid)
	}

	status, err := procs.ReadFile(base + "/status")
	if err != nil {
		return Subject{}, fmt.Errorf("peer: read status for %d: %w", pid, err)
	}
	realUid, realGid, ok := parseStatusIDs(status)
	if !ok {
		return Subject{}, fmt.Errorf("peer: status for %d carries no uid/gid", pid)
	}
	if realUid != uid || realGid != gid {
		return Subject{}, fmt.Errorf("peer: pid %d is now %d:%d, not the %d:%d the connection reported",
			pid, realUid, realGid, uid, gid)
	}
	groups, err := mapGroups(gidMap, parseGroups(status))
	if err != nil {
		return Subject{}, fmt.Errorf("peer: pid %d: %w", pid, err)
	}

	subj := Subject{
		Pid:    pid,
		Uid:    mappedUid,
		Gid:    mappedGid,
		Groups: groups,
	}

	if exe, err := procs.ReadLink(base + "/exe"); err == nil {
		subj.Exe = cleanExe(exe)
	}
	if cgroup, err := readCgroup(procs, base); err == nil {
		subj.Cgroup = cgroup
	}

	return subj, nil
}

// idMap is one line of a uid_map/gid_map file: ids [inside, inside+count) in
// the peer's namespace correspond to [outside, outside+count) in the
// daemon's namespace.
type idMap struct {
	inside  uint64
	outside uint64
	count   uint64
}

func readIDMap(procs ProcFS, name string) ([]idMap, error) {
	data, err := procs.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("peer: read %s: %w", name, err)
	}
	return parseIDMap(data)
}

func parseIDMap(data []byte) ([]idMap, error) {
	var maps []idMap
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 3 {
			return nil, fmt.Errorf("peer: malformed id map line %q", line)
		}
		var m idMap
		for i, field := range fields {
			n, err := strconv.ParseUint(field, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("peer: malformed id map line %q", line)
			}
			switch i {
			case 0:
				m.inside = n
			case 1:
				m.outside = n
			case 2:
				m.count = n
			}
		}
		maps = append(maps, m)
	}
	if len(maps) == 0 {
		return nil, errors.New("peer: empty id map")
	}
	return maps, nil
}

// translateID maps a peer-namespace id into the daemon's namespace using the
// first mapping line whose range covers it.
func translateID(maps []idMap, id uint32) (uint32, bool) {
	for _, m := range maps {
		if uint64(id) >= m.inside && uint64(id)-m.inside < m.count {
			return uint32(m.outside + (uint64(id) - m.inside)), true
		}
	}
	return 0, false
}

// mapGroups translates the supplementary group list into the daemon's
// namespace. A group with no mapping has no host meaning; because a partial
// group list is not the peer, resolution fails rather than dropping it.
func mapGroups(maps []idMap, groups []uint32) ([]uint32, error) {
	mapped := make([]uint32, 0, len(groups))
	for _, g := range groups {
		m, ok := translateID(maps, g)
		if !ok {
			return nil, fmt.Errorf("group %d has no host mapping", g)
		}
		mapped = append(mapped, m)
	}
	return mapped, nil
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

// parseStatusIDs extracts the real uid and gid from a status file body. The
// ids are expressed in the peer's own user namespace, like the credentials
// reported for the connection.
func parseStatusIDs(status []byte) (uid, gid uint32, ok bool) {
	var haveUid, haveGid bool
	for _, line := range strings.Split(string(status), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		var n uint64
		var err error
		switch fields[0] {
		case "Uid:":
			n, err = strconv.ParseUint(fields[1], 10, 32)
			uid, haveUid = uint32(n), true
		case "Gid:":
			n, err = strconv.ParseUint(fields[1], 10, 32)
			gid, haveGid = uint32(n), true
		default:
			continue
		}
		if err != nil {
			return 0, 0, false
		}
	}
	return uid, gid, haveUid && haveGid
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
