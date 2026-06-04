package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/KnowOneActual/go-mxcheck/src/api"
	"github.com/KnowOneActual/go-mxcheck/src/cli"
	"github.com/KnowOneActual/go-mxcheck/src/verifier"
)

func main() {
	serveMode := false
	port := "8080"

	// Check if the user specified the server mode.
	// We handle this here to keep the CLI flags separate if needed,
	// or allow running 'go-mxcheck serve <port>'
	for i, arg := range os.Args {
		if arg == "-serve" || arg == "--serve" || arg == "serve" {
			serveMode = true
			// If there is an argument after 'serve', check if it's a port number
			if i+1 < len(os.Args) && !strings.HasPrefix(os.Args[i+1], "-") {
				port = os.Args[i+1]
			}
			break
		}
	}

	if serveMode {
		cfg := verifier.DefaultConfig()
		v := verifier.NewVerifier(cfg)
		srv := api.NewServer(v)
		if err := srv.Start(port); err != nil {
			fmt.Fprintf(os.Stderr, "Server failed to start: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	// Run command line verifier
	os.Exit(cli.Run(os.Args))
}
