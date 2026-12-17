package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"text/tabwriter"

	chain_selectors "github.com/smartcontractkit/chain-selectors"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: selector <selector>")
		return 2
	}

	selector, err := strconv.ParseUint(args[0], 10, 64)
	if err != nil {
		fmt.Fprintf(stderr, "invalid selector %q: expected an unsigned integer\n", args[0])
		return 2
	}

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

	chainID, err := chain_selectors.GetChainIDFromSelector(selector)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	name := details.ChainName
	if name == "" {
		name = "(unnamed)"
	}

	w := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "SELECTOR\tFAMILY\tCHAIN ID\tNAME\tNETWORK\tDEPRECATED")
	fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n", details.ChainSelector, family, chainID, name, details.NetworkType, yesNo(details.Deprecated))
	if err := w.Flush(); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func yesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}
