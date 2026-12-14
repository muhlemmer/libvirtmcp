// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Config
		wantErr error
	}{
		{
			name: "defaults",
			want: Config{URI: "qemu:///system", ReadOnly: true, Transport: "stdio"},
		},
		{
			name: "overrides",
			args: []string{"--uri=test:///default", "--read-only=false", "--transport=stdio"},
			want: Config{URI: "test:///default", ReadOnly: false, Transport: "stdio"},
		},
		{
			name:    "rejected transport",
			args:    []string{"--transport=http"},
			wantErr: errors.New("unsupported transport \"http\": only stdio is supported"),
		},
		{
			name:    "space-separated bool value",
			args:    []string{"--read-only", "false"},
			wantErr: errors.New(`unexpected arguments ["false"] (use --flag=value)`),
		},
		{
			name:    "positional argument",
			args:    []string{"qemu:///session"},
			wantErr: errors.New(`unexpected arguments ["qemu:///session"] (use --flag=value)`),
		},
		{
			name:    "help",
			args:    []string{"--help"},
			wantErr: flag.ErrHelp,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args, io.Discard)
			if tt.wantErr != nil {
				if err == nil || err.Error() != tt.wantErr.Error() {
					t.Fatalf("Parse() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Parse() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseHelpNamesEveryFlag(t *testing.T) {
	var out bytes.Buffer
	if _, err := Parse([]string{"-h"}, &out); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("Parse(-h) error = %v, want flag.ErrHelp", err)
	}
	flagSet(new(Config), io.Discard).VisitAll(func(f *flag.Flag) {
		if !strings.Contains(out.String(), "-"+f.Name) {
			t.Errorf("help output does not mention flag %q:\n%s", f.Name, out.String())
		}
	})
}
