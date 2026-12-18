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
			name:    "unknown flag",
			args:    []string{"-x", "base"},
			wantErr: "unknown flag",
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
			rows := parseRows(t, stdout.String())
			if len(rows) != 1 {
				t.Fatalf("got %d rows, want 1:\n%s", len(rows), stdout.String())
			}
			if strings.Join(rows[0], "|") != strings.Join(tt.want, "|") {
				t.Fatalf("row = %v, want %v", rows[0], tt.want)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	rc := run([]string{"-h"}, &stdout, &stderr)
	if rc != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", rc, stderr.String())
	}
	if !strings.Contains(stdout.String(), "usage: selector") {
		t.Fatalf("stdout = %q, want usage text", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunNameSearch(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantFirst []string
		wantErr   string
		wantRC    int
	}{
		{
			name:      "out-of-order words",
			args:      []string{"shasta", "tron"},
			wantFirst: []string{"13231703482326770597", "tron", "2494104990", "tron-testnet-shasta", "testnet", "no"},
		},
		{
			name:      "separator agnostic",
			args:      []string{"base", "sepolia"},
			wantFirst: []string{"10344971235874465080", "evm", "84532", "ethereum-testnet-sepolia-base-1", "testnet", "no"},
		},
		{
			name:      "abbreviation",
			args:      []string{"bsc"},
			wantFirst: []string{"11344663589394136015", "evm", "56", "binance_smart_chain-mainnet", "mainnet", "no"},
		},
		{
			name:      "family and network filters anywhere",
			args:      []string{"shasta", "tron", "-f", "tron", "-t", "testnet"},
			wantFirst: []string{"13231703482326770597", "tron", "2494104990", "tron-testnet-shasta", "testnet", "no"},
		},
		{
			name:    "unknown family",
			args:    []string{"-f", "cosmos", "foo"},
			wantErr: "unknown chain family",
			wantRC:  2,
		},
		{
			name:    "invalid network type",
			args:    []string{"-t", "devnet", "foo"},
			wantErr: "invalid network type",
			wantRC:  2,
		},
		{
			name:    "no matches",
			args:    []string{"zzzzzzzz"},
			wantErr: "no chain name matches",
			wantRC:  1,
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
			rows := parseRows(t, stdout.String())
			if len(rows) == 0 {
				t.Fatalf("no rows returned:\n%s", stdout.String())
			}
			if len(rows) > maxResults {
				t.Fatalf("got %d rows, want at most %d", len(rows), maxResults)
			}
			if strings.Join(rows[0], "|") != strings.Join(tt.wantFirst, "|") {
				t.Fatalf("first row = %v, want %v", rows[0], tt.wantFirst)
			}
		})
	}
}

func parseRows(t *testing.T, out string) [][]string {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected header and rows, got:\n%s", out)
	}
	rows := make([][]string, 0, len(lines)-1)
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) != 6 {
			t.Fatalf("row = %q, want 6 fields", line)
		}
		rows = append(rows, fields)
	}
	return rows
}
