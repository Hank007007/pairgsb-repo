//go:build linux

package peer

import (
	"net"
	"syscall"
)

// ConnCred returns the credentials the kernel recorded for a connected unix
// socket peer.
func ConnCred(conn *net.UnixConn) (pid int32, uid, gid uint32, err error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0, 0, 0, err
	}
	var cred *syscall.Ucred
	var sockErr error
	if err = raw.Control(func(fd uintptr) {
		cred, sockErr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil {
		return 0, 0, 0, err
	}
	if sockErr != nil {
		return 0, 0, 0, sockErr
	}
	if cred == nil {
		return 0, 0, 0, ErrNoConnCred
	}
	return cred.Pid, cred.Uid, cred.Gid, nil
}
