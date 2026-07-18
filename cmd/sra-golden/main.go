package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Alan/SoftwareCompiler/internal/sra/golden"
)

func main() {
	root := "packages/sra-schema"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := golden.ValidateTree(abs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("OK: sra-schema schema + golden fixtures validated")
}
