package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/0xkeyhyg/keyscope/internal/adapter"
)

func main() {
	chain := flag.String("chain", "", "chain: evm|solana|cosmos|flow")
	account := flag.String("account", "", "account address to audit")
	flag.Parse()

	if *chain == "" || *account == "" {
		fmt.Fprintln(os.Stderr, "usage: keyscope -chain <chain> -account <address>")
		os.Exit(2)
	}
	a, ok := adapter.Registry[*chain]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown chain %q\n", *chain)
		os.Exit(2)
	}
	mods, err := a.Modules(*account)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("modules:", len(mods))
}

var noReport *bool
func init() { noReport = flag.Bool("no-report", false, "print findings only, skip the weight table") }

// TODO: exit code table

func usage() { fmt.Fprintln(os.Stderr, "keyscope -chain <c> -account <a> [-no-report]") }

func fail(code int, format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(code)
}
