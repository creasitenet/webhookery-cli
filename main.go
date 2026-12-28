// Command webhookery reads the webhooks captured by the service, from a
// terminal: follow them live, relay them to a local server, or send one
// again.
//
// The service never reaches a private address, so a capture that has to
// land on localhost goes through this command.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// errUsage means the arguments did not make a command out.
var errUsage = errors.New("usage")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		if errors.Is(err, errUsage) {
			printUsage(os.Stderr)
			os.Exit(2)
		}

		fmt.Fprintln(os.Stderr, "webhookery: "+err.Error())
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errUsage
	}

	switch args[0] {
	case "tail":
		return runTail(ctx, args[1:])
	case "listen":
		return runListen(ctx, args[1:])
	case "replay":
		return runReplay(ctx, args[1:])
	case "version", "--version", "-v":
		return runVersion()
	case "help", "-h", "--help":
		printUsage(os.Stdout)
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func printUsage(out *os.File) {
	fmt.Fprint(out, `webhookery reads the webhooks captured by the service.

usage:
  webhookery tail   [flags]                        follow the captures as they arrive
  webhookery listen --to URL [flags]               relay the captures to a local server
  webhookery replay --request ID [--to URL]        send one capture again
  webhookery version                               print the version of the command

flags:
  --url URL           inspection URL of the bin; the view key is read from the fragment
  --endpoint ID       id of the endpoint to read
  --view-key KEY      view key of the bin
  --api-key KEY       API key (wk_...)
  --base-url URL      address of the service (default https://webhookery.com)
  --json              print the captures as JSON lines
  --help              this text

environment:
  WEBHOOKERY_URL, WEBHOOKERY_ENDPOINT, WEBHOOKERY_VIEW_KEY, WEBHOOKERY_API_KEY, WEBHOOKERY_BASE_URL
`)
}
