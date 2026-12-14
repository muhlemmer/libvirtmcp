// SPDX-License-Identifier: AGPL-3.0-only

// Package config parses the command-line flags of libvirt-mcp.
package config

import (
	"flag"
	"fmt"
	"io"
)

// Config holds the settings parsed from the command line.
type Config struct {
	URI       string
	ReadOnly  bool
	Transport string
}

// Parse parses args (without the program name) into a Config.
// Usage and parse errors are written to out. On -h or --help it returns flag.ErrHelp.
func Parse(args []string, out io.Writer) (Config, error) {
	var cfg Config
	fs := flagSet(&cfg, out)
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	var err error
	switch {
	case fs.NArg() > 0:
		err = fmt.Errorf("unexpected arguments %q (use --flag=value)", fs.Args())
	case cfg.Transport != "stdio":
		err = fmt.Errorf("unsupported transport %q: only stdio is supported", cfg.Transport)
	}
	if err != nil {
		_, _ = fmt.Fprintln(out, "libvirt-mcp:", err)
		return Config{}, err
	}
	return cfg, nil
}

func flagSet(cfg *Config, out io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("libvirt-mcp", flag.ContinueOnError)
	fs.SetOutput(out)
	fs.Usage = func() {
		_, _ = fmt.Fprint(out, "Usage: libvirt-mcp [flags]\n\n")
		fs.PrintDefaults()
	}
	fs.StringVar(&cfg.URI, "uri", "qemu:///system", "libvirt connection URI")
	fs.BoolVar(&cfg.ReadOnly, "read-only", true, "register read tools only (disable with --read-only=false)")
	fs.StringVar(&cfg.Transport, "transport", "stdio", "MCP transport (stdio)")
	return fs
}
