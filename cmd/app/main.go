// Command app is the entry point for nz-audio-envoy.
package main

import (
	"fmt"
	"os"

	"github.com/xanir/nz-audio-envoy/internal/app"
)

func main() {
	if err := app.Run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
