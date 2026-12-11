package main

import (
	"fmt"
	"os"

	"github.com/Silvelle/dz-confa/src/config"
)

func main() {
	if err := config.Translate(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
