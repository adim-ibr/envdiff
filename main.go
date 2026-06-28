package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("envdiff", flag.ContinueOnError)
	fs.SetOutput(stderr)

	leftPath := fs.String("left", "", "path to the left environment file")
	rightPath := fs.String("right", "", "path to the right environment file")
	format := fs.String("format", "text", "output format: text or json")
	showSame := fs.Bool("show-same", false, "include identical keys")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *leftPath == "" || *rightPath == "" {
		fmt.Fprintln(stderr, "envdiff: --left and --right are required")
		return 2
	}

	left, err := ReadEnvFile(*leftPath)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: left: %v\n", err)
		return 2
	}
	right, err := ReadEnvFile(*rightPath)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: right: %v\n", err)
		return 2
	}

	diff := Compute(left, right)
	switch *format {
	case "text":
		WriteText(stdout, diff, *showSame)
	case "json":
		if err := WriteJSON(stdout, diff, *showSame); err != nil {
			fmt.Fprintf(stderr, "envdiff: write json: %v\n", err)
			return 2
		}
	default:
		fmt.Fprintf(stderr, "envdiff: unknown format %q\n", *format)
		return 2
	}

	if diff.HasChanges() {
		return 1
	}
	return 0
}
