package main

import (
	"strings"
	"testing"
)

func TestInitialism(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"binance_smart_chain-mainnet", "bscm"},
		{"tron-testnet-shasta", "tts"},
		{"ethereum-mainnet-base-1", "emb1"},
		{"single", "s"},
		{"a--b__c", "abc"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := initialism(tt.name); got != tt.want {
			t.Errorf("initialism(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestQueryTokens(t *testing.T) {
	got := queryTokens("  Shasta-TRON_testnet ")
	want := []string{"shasta", "tron", "testnet"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("queryTokens() = %v, want %v", got, want)
	}
}

func TestSearchCandidates(t *testing.T) {
	candidates := []searchCandidate{
		newTestCandidate("tron-mainnet"),
		newTestCandidate("tron-testnet-shasta"),
		newTestCandidate("tron-testnet-shasta-evm"),
		newTestCandidate("ethereum-mainnet-base-1"),
		newTestCandidate("ethereum-testnet-sepolia-base-1"),
		newTestCandidate("binance_smart_chain-mainnet"),
		newTestCandidate("binance_smart_chain-testnet"),
		newTestCandidate("metal-mainnet"),
		newTestCandidate("ethereum-mainnet-arbitrum-1-l3x-1"),
	}

	tests := []struct {
		name       string
		query      string
		wantFirst  string
		wantSecond string
		wantNone   bool
	}{
		{name: "out-of-order words", query: "shasta tron", wantFirst: "tron-testnet-shasta"},
		{name: "reordered multiword", query: "base sepolia", wantFirst: "ethereum-testnet-sepolia-base-1"},
		{name: "acronym", query: "bsc", wantFirst: "binance_smart_chain-mainnet"},
		{name: "separator tokens", query: "binance-smart_chain", wantFirst: "binance_smart_chain-mainnet"},
		{name: "exact match first", query: "binance_smart_chain-mainnet", wantFirst: "binance_smart_chain-mainnet", wantSecond: "binance_smart_chain-testnet"},
		{name: "exact match beats longer fuzzy match", query: "metal-mainnet", wantFirst: "metal-mainnet", wantSecond: "ethereum-mainnet-arbitrum-1-l3x-1"},
		{name: "no match", query: "zzzzzzzz", wantNone: true},
		{name: "empty query", query: " -_ ", wantNone: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := searchCandidates(candidates, tt.query)
			if tt.wantNone {
				if len(got) != 0 {
					t.Fatalf("got %d results, want none", len(got))
				}
				return
			}
			if len(got) == 0 {
				t.Fatalf("got no results, want first %q", tt.wantFirst)
			}
			if got[0].name != tt.wantFirst {
				t.Fatalf("first result = %q, want %q", got[0].name, tt.wantFirst)
			}
			if tt.wantSecond != "" && (len(got) < 2 || got[1].name != tt.wantSecond) {
				t.Fatalf("results = %v, want second result %q", got, tt.wantSecond)
			}
			if len(got) > maxResults {
				t.Fatalf("got %d results, want at most %d", len(got), maxResults)
			}
		})
	}
}

func newTestCandidate(name string) searchCandidate {
	lower := strings.ToLower(name)
	return searchCandidate{
		name:    lower,
		acronym: initialism(lower),
	}
}
