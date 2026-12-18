package main

import (
	"sort"
	"strings"
	"unicode"

	"github.com/sahilm/fuzzy"

	chain_selectors "github.com/smartcontractkit/chain-selectors"
)

const (
	maxResults = 5
	// acronymBoost keeps abbreviation matches above accidental fuzzy subsequences.
	acronymBoost = 100
)

type searchCandidate struct {
	selector uint64
	details  chain_selectors.ChainDetails
	name     string
	acronym  string
	score    int
}

type candidateSource []searchCandidate

func (s candidateSource) Len() int            { return len(s) }
func (s candidateSource) String(i int) string { return s[i].name }

func searchCandidates(candidates []searchCandidate, query string) []searchCandidate {
	exactName := strings.ToLower(query)
	tokens := queryTokens(query)
	if len(tokens) == 0 {
		return nil
	}

	filteredCandidates := append([]searchCandidate(nil), candidates...)
	for _, token := range tokens {
		matches := fuzzy.FindFromNoSort(token, candidateSource(filteredCandidates))
		if len(matches) == 0 {
			return nil
		}

		next := make([]searchCandidate, 0, len(matches))
		for _, match := range matches {
			candidate := filteredCandidates[match.Index]
			candidate.score += match.Score
			if len(token) >= 2 && strings.HasPrefix(candidate.acronym, token) {
				candidate.score += acronymBoost
			}
			next = append(next, candidate)
		}
		filteredCandidates = next
	}

	sort.SliceStable(filteredCandidates, func(i, j int) bool {
		if exactI, exactJ := filteredCandidates[i].name == exactName, filteredCandidates[j].name == exactName; exactI != exactJ {
			return exactI
		}
		if filteredCandidates[i].score != filteredCandidates[j].score {
			return filteredCandidates[i].score > filteredCandidates[j].score
		}
		return len(filteredCandidates[i].name) < len(filteredCandidates[j].name)
	})

	if len(filteredCandidates) > maxResults {
		filteredCandidates = filteredCandidates[:maxResults]
	}
	return filteredCandidates
}

func queryTokens(query string) []string {
	return strings.FieldsFunc(strings.ToLower(query), func(r rune) bool {
		return unicode.IsSpace(r) || r == '-' || r == '_'
	})
}

func initialism(name string) string {
	var b strings.Builder
	atSegmentStart := true
	for _, r := range name {
		if r == '-' || r == '_' {
			atSegmentStart = true
			continue
		}
		if atSegmentStart {
			b.WriteRune(r)
			atSegmentStart = false
		}
	}
	return b.String()
}

func loadCandidates(family, networkType string) ([]searchCandidate, error) {
	var (
		selectors []uint64
		err       error
	)
	if family != "" {
		selectors, err = chain_selectors.SelectorsByFamily(family)
		if err != nil {
			return nil, err
		}
	} else {
		selectors = chain_selectors.AllSelectors()
	}

	candidates := make([]searchCandidate, 0, len(selectors))
	for _, selector := range selectors {
		details, err := chain_selectors.GetChainDetails(selector)
		if err != nil {
			return nil, err
		}
		if details.ChainName == "" {
			continue
		}
		if networkType != "" && string(details.NetworkType) != networkType {
			continue
		}

		name := strings.ToLower(details.ChainName)
		candidates = append(candidates, searchCandidate{
			selector: selector,
			details:  details,
			name:     name,
			acronym:  initialism(name),
		})
	}
	return candidates, nil
}
