// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestServerInfo(t *testing.T) {
	ctx := t.Context()
	ct, st := mcp.NewInMemoryTransports()
	ss, err := newServer().Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })

	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })

	info := cs.InitializeResult().ServerInfo
	if info.Name != "libvirt-mcp" || info.Version != version {
		t.Errorf("ServerInfo = %+v, want name libvirt-mcp version %q", info, version)
	}
}
