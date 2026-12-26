package main

import (
	"fmt"
	"github.com/timasin/agent-wrapped/internal/autopsy"
	"os"
)

func main() {
	if err := autopsy.Run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
