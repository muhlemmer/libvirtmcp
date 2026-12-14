# libvirtmcp

MCP server for libvirtd in Go. Ships as a single static binary.

Roadmap: GitHub milestones 1–4 and the `epic`-labelled issues #1–#17. Check the epic before
starting work, and link implementation issues to it as sub-issues.

## Hard constraints

- `CGO_ENABLED=0` always. Add no dependency that imports `C` (libvirt.org/go/libvirt is cgo, so it is out).
- Stack: `github.com/modelcontextprotocol/go-sdk/mcp`, `github.com/digitalocean/go-libvirt`,
  `libvirt.org/go/libvirtxml`. Tools return structured JSON DTOs, never raw libvirt XML.
- Every tool has an operation class: `read`, `mutate` or `destructive`. `--read-only` is the
  default. A tool above the policy level is neither registered nor callable. Every destructive
  call goes through the elicitation gate and fails closed.
- stdout is the stdio MCP stream. Logs and audit records go to stderr or a file, never stdout,
  and never through MCP logging (deprecated by SEP-2577).
- Every `.go` file starts with `// SPDX-License-Identifier: AGPL-3.0-only` then a blank line
  (goheader enforces it). Verify with `make check`.

## Gotchas (verified against the library sources)

- go-sdk ≥ v1.7 on protocol `2026-07-28`: `ServerSession.Elicit` returns an error. Return
  `InputRequests` + `RequestState` (SEP-2322) instead, and sign `RequestState` with an HMAC,
  because the client echoes it back. Older protocols, including stateful Streamable HTTP
  (at most `2025-11-25`), still use `Elicit`.
- go-libvirt: `Connect()` hard-codes `qemu:///system`, so always call `ConnectToURI`. Build
  the client with `NewWithDialer`; `New(net.Conn)` cannot reconnect. It never reconnects by
  itself: after a drop it closes `Disconnected()` and RPCs fail with `EINVAL`. Fetch
  `Disconnected()` again after each connect. Never retry mutating calls automatically.
- go-libvirt transports: unix, tcp, tls, libssh only. No SASL, and `qemu+ssh` is not
  supported (use `qemu+libssh`).
- `test:///default` runs inside the daemon, so integration tests need a monolithic
  `libvirtd` (in a container, libvirt ≥ 10.6). Its state is shared by every connection; use
  per-test fixture URIs (`test:///abs/path.xml`) for isolation. The test driver detaches
  devices only via `DomainDetachDeviceAlias`, so give attached devices `ua-` aliases.
