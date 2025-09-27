package main

import (
	"fmt"

	"github.com/jamesmcdonald/secret/internal/version"
)

func main() {
	fmt.Printf("Version %s [%s]\n", version.Version, version.Commit)
}
