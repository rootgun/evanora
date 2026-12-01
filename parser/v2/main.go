// parser-v2 — парсер лидов v2 (каркас Ф2).
package main

import (
	"os"

	"evanora/parser/v2/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:]))
}
