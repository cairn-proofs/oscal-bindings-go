// Command specfetch downloads the pinned spec artifact archive to the local cache, checks its hash, and prints the
// cache path.
package main

import (
	"fmt"
	"os"

	"github.com/cairn-proofs/oscal-bindings-go/internal/specartifact"
)

func main() {
	src, err := specartifact.Pinned()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	path, _, err := src.Ensure()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(path)
}
