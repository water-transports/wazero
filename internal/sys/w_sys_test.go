// Copyright 2026 The WATER Authors. All rights reserved.
// Use of this source code is governed by Apache 2 license
// that can be found in the LICENSE file.

package sys

import (
	"io"
	"net"
	"testing"
	"time"

	"github.com/tetratelabs/wazero/internal/testing/require"
)

// A connection that the host inserts stays open when the guest closes its file
// descriptor, and when the guest's files are closed with the module. water-go
// relies on this: it still reads from and writes to these connections after
// the guest has exited, and closes them itself.
func TestContext_InsertTCPConn_Close(t *testing.T) {
	c := Context{}
	require.NoError(t, c.InitFSContext(nil, nil, nil, nil, nil, nil))

	tcp, peer := tcpConnPair(t)
	fd, ok := c.InsertTCPConn(tcp)
	require.True(t, ok)
	require.EqualErrno(t, 0, c.fsc.CloseFile(fd))
	requireOpen(t, tcp, peer)

	_, ok = c.InsertTCPConn(tcp)
	require.True(t, ok)
	require.NoError(t, c.fsc.Close())
	requireOpen(t, tcp, peer)
}

// tcpConnPair returns both ends of a TCP connection.
func tcpConnPair(t *testing.T) (tcp *net.TCPConn, peer net.Conn) {
	listen, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listen.Close()

	tcpAddr, err := net.ResolveTCPAddr("tcp", listen.Addr().String())
	require.NoError(t, err)
	tcp, err = net.DialTCP("tcp", nil, tcpAddr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tcp.Close() })

	peer, err = listen.Accept()
	require.NoError(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	return tcp, peer
}

// requireOpen requires that tcp and peer can still send to each other.
func requireOpen(t *testing.T, tcp *net.TCPConn, peer net.Conn) {
	for _, conns := range [][2]net.Conn{{tcp, peer}, {peer, tcp}} {
		from, to := conns[0], conns[1]
		_, err := from.Write([]byte("wazero"))
		require.NoError(t, err)

		require.NoError(t, to.SetReadDeadline(time.Now().Add(5*time.Second)))
		buf := make([]byte, len("wazero"))
		_, err = io.ReadFull(to, buf)
		require.NoError(t, err)
		require.Equal(t, "wazero", string(buf))
	}
}
