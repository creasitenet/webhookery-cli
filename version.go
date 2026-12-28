package main

import (
	"fmt"
	"runtime"
)

// version is the version of the command. The release workflow writes it into
// the binary when it builds it; a binary built by hand says "dev".
var version = "dev"

// commit is the commit the binary was built from, when it is known.
var commit = "none"

// versionString gives the version line of the command.
func versionString() string {
	return fmt.Sprintf("webhookery %s (%s, %s/%s)", version, commit, runtime.GOOS, runtime.GOARCH)
}

// runVersion prints the version of the command.
func runVersion() error {
	fmt.Println(versionString())
	return nil
}
