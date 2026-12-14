# libvirtmcp

MCP server for libvirtd, written in Go and shipped as a single static binary
(`CGO_ENABLED=0`). It speaks MCP over stdio; logs go to stderr, never stdout.

## Flags

```
Usage: libvirt-mcp [flags]

  -read-only
    	register read tools only (disable with --read-only=false) (default true)
  -transport string
    	MCP transport (stdio) (default "stdio")
  -uri string
    	libvirt connection URI (default "qemu:///system")
```

## Development

`make check` runs vet, tests, golangci-lint and the static-binary check; `make build`
writes `bin/libvirt-mcp`.

Every `.go` file starts with `// SPDX-License-Identifier: AGPL-3.0-only` followed by a
blank line; the linter enforces it.
