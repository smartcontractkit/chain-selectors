# Selector CLI

Find a blockchain's CCIP chain selector without digging through YAML files.

You can search by a chain name, a few words from the name, an abbreviation, or the selector itself.

## Install

You need [Go](https://go.dev/dl/) installed.

From the `chain-selectors` repository, run:

```sh
cd cmd/selector
go install .
```

This installs a command named `selector`. If your shell cannot find it, add Go's bin directory to your PATH:

```sh
export PATH="$HOME/go/bin:$PATH"
```

## Find a chain

Search by name:

```sh
selector ethereum
selector metal
selector solana
```

You do not need the full name. Use the words you remember, in any order:

```sh
selector base sepolia
selector shasta tron
```

Abbreviations work too:

```sh
selector bsc
```

An exact name is always shown first. Other close matches follow, with at most five results.

## Look up a selector

If you already have the selector, pass it directly:

```sh
selector 5009297550715157269
```

Example output:

```text
SELECTOR              FAMILY  CHAIN ID  NAME              NETWORK  DEPRECATED
5009297550715157269   evm     1         ethereum-mainnet  mainnet  no
```

## Narrow the results

Filter by chain family with `-f`:

```sh
selector -f solana solana
selector -f tron shasta
```

Filter by network type with `-t`:

```sh
selector -t mainnet ethereum
selector -t testnet base
```

You can use both filters together:

```sh
selector -f evm -t mainnet metal
```

## Get help

```sh
selector --help
```

or:

```sh
selector -h
```

## Update the CLI

After pulling new chain data, reinstall the command:

```sh
cd /path/to/chain-selectors
git pull
cd cmd/selector
go install .
```

`git pull` updates the source code, but not the installed `selector` command. Running `go install .` again rebuilds it with the latest chain data.
