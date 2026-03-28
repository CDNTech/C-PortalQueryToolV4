/*
Copyright © 2025 Patrick Buick <patrick.buick@fleetcomplete.com>
This file is part of CLI application fchubquerytool.
*/
package main

import (
	"fc/c+querytool/cmd"

	"fmt"
	"os"
	"time"
)

const lineseparator = "――――――――――――――――――――"

// Variables used globally throughout the program. I'm not keen, but it works for rapid development.
var compileDate string

func main() {
	start := time.Now()
	fmt.Fprintf(os.Stderr, "\n%s\nThanks for using c+querytool built on %s\n", lineseparator, compileDate)

	cmd.Execute()
	end := time.Now()
	fmt.Fprintf(os.Stderr, "\nTotal Elapsed time: %v\n%s\n", end.Sub(start), lineseparator)
}
