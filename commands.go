package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
)

// errHelp means the user asked for the usage.
var errHelp = errors.New("help")

// errStop ends a command that reached its count.
var errStop = errors.New("stop")

// setup parses the flags of a command and gives the common ones back.
func setup(name string, args []string, extra func(fs *flag.FlagSet)) (*CommonFlags, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() { printUsage(os.Stderr) }

	common := &CommonFlags{}
	common.add(fs)

	if extra != nil {
		extra(fs)
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage(os.Stdout)
			return nil, errHelp
		}

		return nil, errUsage
	}

	return common, nil
}

// runTail follows the captures as they arrive.
func runTail(ctx context.Context, args []string) error {
	var last int
	var count int

	common, err := setup("tail", args, func(fs *flag.FlagSet) {
		fs.IntVar(&last, "last", 0, "print the last captures before following")
		fs.IntVar(&count, "count", 0, "stop after that many captures")
	})
	if err != nil {
		if errors.Is(err, errHelp) {
			return nil
		}

		return err
	}

	target, err := common.resolve()
	if err != nil {
		return err
	}

	client := NewClient(target)

	printed := 0

	if last > 0 {
		captures, err := client.ListRequests(ctx, target.Endpoint, last)
		if err != nil {
			return err
		}

		// The list comes the most recent first: it is printed the other way.
		for i := len(captures) - 1; i >= 0; i-- {
			printSummary(captures[i], common.JSON)
			printed++
		}
	}

	// The count counts every line printed, the ones of the list included.
	if count > 0 && printed >= count {
		return nil
	}

	err = follow(ctx, client, target.Endpoint, func(event StreamEvent) error {
		printSummary(event.Summary(), common.JSON)
		printed++

		if count > 0 && printed >= count {
			return errStop
		}

		return nil
	})

	if errors.Is(err, errStop) {
		return nil
	}

	return err
}

// runListen relays the captures to a local server, as they arrive.
func runListen(ctx context.Context, args []string) error {
	var to string
	var timeout time.Duration
	var headers headerList

	common, err := setup("listen", args, func(fs *flag.FlagSet) {
		fs.StringVar(&to, "to", "", "local URL that receives the captures")
		fs.DurationVar(&timeout, "timeout", 10*time.Second, "timeout of the local call")
		fs.Var(&headers, "header", "extra header, as 'Name: value' (can be repeated)")
	})
	if err != nil {
		if errors.Is(err, errHelp) {
			return nil
		}

		return err
	}

	target, err := common.resolve()
	if err != nil {
		return err
	}

	local, err := parseLocalURL(to)
	if err != nil {
		return err
	}

	extra, err := parseHeaders(headers)
	if err != nil {
		return err
	}

	client := NewClient(target)
	sender := &http.Client{Timeout: timeout}

	return follow(ctx, client, target.Endpoint, func(event StreamEvent) error {
		capture, err := client.GetRequest(ctx, target.Endpoint, event.RequestID)
		if err != nil {
			// A capture that cannot be read does not stop the relay.
			warn("could not read the capture " + event.RequestID + ": " + err.Error())
			return nil
		}

		result, err := Relay(ctx, sender, local, capture, extra)
		if err != nil {
			warn(fmt.Sprintf("%s %s: %s", capture.Method, local, err))
			return nil
		}

		printRelay(capture, local, result, common.JSON)
		return nil
	})
}

// runReplay sends one capture again.
func runReplay(ctx context.Context, args []string) error {
	var requestID string
	var useLast bool
	var to string
	var destination string

	common, err := setup("replay", args, func(fs *flag.FlagSet) {
		fs.StringVar(&requestID, "request", "", "id of the capture to send again")
		fs.BoolVar(&useLast, "last", false, "send the most recent capture again")
		fs.StringVar(&to, "to", "", "local URL that receives the capture")
		fs.StringVar(&destination, "destination", "", "id of a destination registered on the service")
	})
	if err != nil {
		if errors.Is(err, errHelp) {
			return nil
		}

		return err
	}

	target, err := common.resolve()
	if err != nil {
		return err
	}

	client := NewClient(target)

	if requestID == "" {
		if !useLast {
			return errors.New("no capture to send again: give --request or --last")
		}

		captures, err := client.ListRequests(ctx, target.Endpoint, 1)
		if err != nil {
			return err
		}

		if len(captures) == 0 {
			return errors.New("no capture to send again")
		}

		requestID = captures[0].ID
	}

	// Without a local address, the service replays the capture itself, to a
	// destination it knows.
	if to == "" {
		if destination == "" {
			return errors.New("no address: give --to for a local server, or --destination for one the service knows")
		}

		result, err := client.Replay(ctx, target.Endpoint, requestID, destination)
		if err != nil {
			return err
		}

		printReplay(result, common.JSON)
		return nil
	}

	local, err := parseLocalURL(to)
	if err != nil {
		return err
	}

	capture, err := client.GetRequest(ctx, target.Endpoint, requestID)
	if err != nil {
		return err
	}

	result, err := Relay(ctx, &http.Client{Timeout: 10 * time.Second}, local, capture, nil)
	if err != nil {
		return err
	}

	printRelay(capture, local, result, common.JSON)
	return nil
}

// parseLocalURL reads the address that receives the captures.
func parseLocalURL(raw string) (*url.URL, error) {
	if raw == "" {
		return nil, errors.New("no local address: give --to")
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid local address %q: %w", raw, err)
	}

	if parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("invalid local address %q", raw)
	}

	return parsed, nil
}

// parseHeaders reads the headers given on the command line.
func parseHeaders(values []string) ([]Header, error) {
	headers := make([]Header, 0, len(values))

	for _, value := range values {
		header, err := parseHeader(value)
		if err != nil {
			return nil, err
		}

		headers = append(headers, header)
	}

	return headers, nil
}
