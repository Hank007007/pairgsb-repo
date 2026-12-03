//go:build !linux

package peer

import "net"

// ConnCred returns the credentials the kernel recorded for a connected unix
// socket peer. Platforms without a peer-credential facility report an error.
func ConnCred(conn *net.UnixConn) (pid int32, uid, gid uint32, err error) {
	_ = conn
	return 0, 0, 0, ErrNoConnCred
}
