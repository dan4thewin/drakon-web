package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"drakon-web/internal/drakon"
	"drakon-web/internal/server"
)

var (
	addr     = flag.String("addr", ":8340", "listen address")
	dataDir  = flag.String("data", "", "directory for .drakon files")
	validate = flag.Bool("validate", false, "validate files and exit (no server)")
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: drakon-web [flags] [file...]\n\n")
		fmt.Fprintf(os.Stderr, "Modes:\n")
		fmt.Fprintf(os.Stderr, "  drakon-web -data dir          Serve all .drakon files in dir\n")
		fmt.Fprintf(os.Stderr, "  drakon-web file.drakon        Serve file (data dir = file's parent)\n")
		fmt.Fprintf(os.Stderr, "  drakon-web -validate *.drakon Validate files and exit\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *validate {
		os.Exit(runValidate(flag.Args()))
	}

	dir := resolveDataDir(*dataDir, flag.Args())

	srv, err := server.New(dir, "static", "bridge.js", "index.html")
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("drakon-web listening on %s, data dir: %s", *addr, srv.DataDir())
	log.Fatal(http.ListenAndServe(*addr, srv))
}

// resolveDataDir figures out the data directory from flags and positional args.
//
//   - If -data is set, use it.
//   - If a single file is given, use its parent directory.
//   - Otherwise, default to ".".
func resolveDataDir(dataFlag string, args []string) string {
	if dataFlag != "" {
		return dataFlag
	}
	if len(args) == 1 {
		abs, err := filepath.Abs(args[0])
		if err == nil {
			return filepath.Dir(abs)
		}
	}
	return "."
}

// runValidate validates one or more .drakon files and prints results.
// Returns 0 if all valid, 1 if any errors.
func runValidate(files []string) int {
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "drakon-web -validate: no files specified")
		return 2
	}

	hasErrors := false
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: %s: %v\n", f, err)
			hasErrors = true
			continue
		}

		result := drakon.Validate(data)

		for _, w := range result.Warnings {
			fmt.Printf("  WARN: %s: %s\n", f, w)
		}
		for _, e := range result.Errors {
			fmt.Printf("  ERROR: %s: %s\n", f, e)
		}

		if result.Valid() {
			fmt.Printf("  OK: %s\n", f)
		} else {
			hasErrors = true
		}
	}

	return boolToExit(hasErrors)
}

func boolToExit(hasErrors bool) int {
	if hasErrors {
		return 1
	}
	return 0
}
