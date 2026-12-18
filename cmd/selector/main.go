package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	chain_selectors "github.com/smartcontractkit/chain-selectors"
)

type options struct {
	family      string
	networkType string
}

type result struct {
	selector   uint64
	family     string
	chainID    string
	name       string
	network    string
	deprecated bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

var errHelp = errors.New("help requested")

func run(args []string, stdout, stderr io.Writer) int {
	opts, queryArgs, err := parseArgs(args)
	if err == errHelp {
		printUsage(stdout)
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		printUsage(stderr)
		return 2
	}
	if len(queryArgs) == 0 {
		printUsage(stderr)
		return 2
	}

	if len(queryArgs) == 1 {
		if selector, err := strconv.ParseUint(queryArgs[0], 10, 64); err == nil {
			return runSelector(selector, opts, stdout, stderr)
		}
	}
	return runSearch(strings.Join(queryArgs, " "), opts, stdout, stderr)
}

func parseArgs(args []string) (options, []string, error) {
	var (
		opts  options
		query []string
	)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return opts, nil, errHelp
		case arg == "-f":
			if i+1 >= len(args) {
				return opts, nil, fmt.Errorf("flag %s requires a value", arg)
			}
			i++
			opts.family = strings.ToLower(args[i])
		case arg == "-t":
			if i+1 >= len(args) {
				return opts, nil, fmt.Errorf("flag %s requires a value", arg)
			}
			i++
			opts.networkType = strings.ToLower(args[i])
		case strings.HasPrefix(arg, "-"):
			return opts, nil, fmt.Errorf("unknown flag %q", arg)
		default:
			query = append(query, arg)
		}
	}

	if opts.family != "" {
		known := false
		for _, family := range chain_selectors.Families() {
			if family == opts.family {
				known = true
				break
			}
		}
		if !known {
			return opts, nil, fmt.Errorf("unknown chain family %q", opts.family)
		}
	}
	if opts.networkType != "" &&
		opts.networkType != string(chain_selectors.NetworkTypeMainnet) &&
		opts.networkType != string(chain_selectors.NetworkTypeTestnet) {
		return opts, nil, fmt.Errorf("invalid network type %q: expected mainnet or testnet", opts.networkType)
	}
	return opts, query, nil
}

func runSelector(selector uint64, opts options, stdout, stderr io.Writer) int {
	details, err := chain_selectors.GetChainDetails(selector)
	if err != nil {
		fmt.Fprintf(stderr, "unknown chain selector %d\n", selector)
		return 1
	}

	family, err := chain_selectors.GetSelectorFamily(selector)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if opts.family != "" && family != opts.family {
		fmt.Fprintf(stderr, "chain selector %d is not in family %s\n", selector, opts.family)
		return 1
	}
	if opts.networkType != "" && string(details.NetworkType) != opts.networkType {
		fmt.Fprintf(stderr, "chain selector %d is not a %s chain\n", selector, opts.networkType)
		return 1
	}

	chainID, err := chain_selectors.GetChainIDFromSelector(selector)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	results := []result{{
		selector:   details.ChainSelector,
		family:     family,
		chainID:    chainID,
		name:       displayName(details.ChainName),
		network:    string(details.NetworkType),
		deprecated: details.Deprecated,
	}}
	if err := writeResults(stdout, results); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func runSearch(query string, opts options, stdout, stderr io.Writer) int {
	candidates, err := loadCandidates(opts.family, opts.networkType)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	matches := searchCandidates(candidates, query)
	if len(matches) == 0 {
		fmt.Fprintf(stderr, "no chain name matches %q\n", query)
		return 1
	}

	results := make([]result, 0, len(matches))
	for _, match := range matches {
		family, err := chain_selectors.GetSelectorFamily(match.selector)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		chainID, err := chain_selectors.GetChainIDFromSelector(match.selector)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		results = append(results, result{
			selector:   match.details.ChainSelector,
			family:     family,
			chainID:    chainID,
			name:       match.details.ChainName,
			network:    string(match.details.NetworkType),
			deprecated: match.details.Deprecated,
		})
	}
	if err := writeResults(stdout, results); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func writeResults(stdout io.Writer, results []result) error {
	w := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "SELECTOR\tFAMILY\tCHAIN ID\tNAME\tNETWORK\tDEPRECATED")
	for _, res := range results {
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n", res.selector, res.family, res.chainID, res.name, res.network, yesNo(res.deprecated))
	}
	return w.Flush()
}

func displayName(name string) string {
	if name == "" {
		return "(unnamed)"
	}
	return name
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: selector [-f family] [-t mainnet|testnet] <selector|name words...>")
	fmt.Fprintln(w, "  -f  filter by chain family (e.g. evm, solana)")
	fmt.Fprintln(w, "  -t  filter by network type (mainnet or testnet)")
}

func yesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}
