// Command storescout is a zero-dependency, cross-platform App Store
// intelligence, price-drop and version tracker CLI. It uses only Apple's
// public iTunes Search/Lookup API and never needs an Apple ID.
package main

import (
	"os"

	"github.com/gitstq/storescout/internal/cli"
)

func main() {
	app := cli.New(os.Stdout, os.Stderr)
	os.Exit(app.Run(os.Args[1:]))
}
