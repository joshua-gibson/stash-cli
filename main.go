// Package stashcli allows snippets to be saved and retrieved from the command line.
package main

import (
	"fmt"

	"github.com/joshua-gibson/stash-cli/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Println(err)
	}
}
