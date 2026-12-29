package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

const usage = `agentic-config - deploy global agent configuration to every enabled provider CLI

Usage:
  agentic-config <command> [flags]

Commands:
  deploy   Deploy AGENTS.md instructions (plus per-provider overlays) and skills to all enabled providers
  update   Redeploy the payload embedded in this binary (same as deploy)
  status   Show missing / in-sync / drifted per provider (exit 1 if any drift)

Flags (deploy, update, status):
  --only <provider>   Only target this provider (repeatable)
  --source <dir>      Read payload from a checkout dir instead of the embedded payload
  -h, --help          Show this help
`

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

type options struct {
	only   stringList
	source string
}

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
	switch args[0] {
	case "-h", "--help", "help":
		if _, err := fmt.Fprint(os.Stdout, usage); err != nil {
			return 1
		}
		return 0
	}
	cmd := args[0]
	if cmd != "deploy" && cmd != "update" && cmd != "status" {
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", cmd, usage)
		return 2
	}

	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var opts options
	fs.Var(&opts.only, "only", "only target this provider (repeatable)")
	fs.StringVar(&opts.source, "source", "", "read payload from this checkout dir instead of the embedded payload")
	fs.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "unexpected argument(s): %s\n", strings.Join(fs.Args(), " "))
		return 2
	}

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	payload, err := loadPayload(opts.source)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	names, err := selectProviders(payload, opts.only)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	if cmd == "status" {
		return runStatus(payload, names, home)
	}
	return runDeploy(payload, names, home, cmd == "update")
}
