// Package app contains the core application logic for nz-audio-envoy.
package app

import (
	"fmt"
	"io"
)

// Run starts the application, writing a startup message to out.
func Run(out io.Writer) error {
	_, err := fmt.Fprintln(out, "nz-audio-envoy: started")
	return err
}
