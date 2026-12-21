// Copyright 2023 The WATER Authors. All rights reserved.
// Use of this source code is governed by Apache 2 license
// that can be found in the LICENSE file.

package sysfs

import (
	"net"

	socketapi "github.com/tetratelabs/wazero/internal/sock"
)

// NewTCPConnFile creates a socketapi.TCPSock for a given *net.TCPConn, which
// can then be used as a preopened file through the WASI API.
//
// The host keeps owning tc. Closing the file, with fd_close or by closing the
// module, does not close tc, so the host can still use it and closes it itself.
// Shutting the file down with sock_shutdown does shut tc down.
func NewTCPConnFile(tc *net.TCPConn) socketapi.TCPConn {
	f := newTcpConn(tc).(*tcpConnFile)
	f.hostOwned = true
	return f
}
