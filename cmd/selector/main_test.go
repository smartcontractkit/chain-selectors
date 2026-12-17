package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunSelectorLookup(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    []string
		wantErr string
		wantRC  int
	}{
		{
			name: "evm mainnet",
			args: []string{"5009297550715157269"},
			want: []string{"5009297550715157269", "evm", "1", "ethereum-mainnet", "mainnet", "no"},
		},
		{
			name: "solana mainnet",
			args: []string{"124615329519749607"},
			want: []string{"124615329519749607", "solana", "5eykt4UsFv8P8NJdTREpY1vzqKqZKvdpKuc147dw2N9d", "solana-mainnet", "mainnet", "no"},
		},
		{
			name: "deprecated chain",
			args: []string{"3768048213127883732"},
			want: []string{"3768048213127883732", "evm", "250", "fantom-mainnet", "mainnet", "yes"},
		},
		{
			name:    "unknown selector",
			args:    []string{"0"},
			wantErr: "unknown chain selector 0",
			wantRC:  1,
		},
		{
			name:    "missing argument",
			args:    nil,
			wantErr: "usage:",
			wantRC:  2,
		},
		{
			name:    "invalid selector",
			args:    []string{"ethereum"},
			wantErr: "invalid selector",
			wantRC:  2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			rc := run(tt.args, &stdout, &stderr)
			if rc != tt.wantRC {
				t.Fatalf("exit code = %d, want %d (stderr: %s)", rc, tt.wantRC, stderr.String())
			}
			if tt.wantErr != "" {
				if !strings.Contains(stderr.String(), tt.wantErr) {
					t.Fatalf("stderr = %q, want substring %q", stderr.String(), tt.wantErr)
				}
				return
			}
			lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
			if len(lines) != 2 {
				t.Fatalf("got %d lines, want 2:\n%s", len(lines), stdout.String())
			}
			got := strings.Fields(lines[1])
			if len(got) != len(tt.want) {
				t.Fatalf("row = %v, want %v", got, tt.want)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Fatalf("row = %v, want %v", got, tt.want)
				}
			}
		})
	}
}
