package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"CodingMerchant/internal/cli"
)

func main() {
	rootFlag := flag.String("root", "", "Workspace root directory (defaults to current working directory)")
	flag.Parse()

	rootDir := *rootFlag
	if rootDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "[Error] resolve cwd: %v\n", err)
			os.Exit(1)
		}
		rootDir = wd
	}
	rootDir = filepath.Clean(rootDir)

	if err := cli.Run(rootDir, flag.Args()); err != nil {
		fmt.Fprintf(os.Stderr, "[Error] %v\n", err)
		os.Exit(1)
	}
}
