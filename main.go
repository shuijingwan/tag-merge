package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "The legacy translation/slug-matching entry is retired. Use wp swq multilingual translate-terms and merge-tags; see README.md.")
	os.Exit(2)
}
