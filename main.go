package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintf(os.Stderr, "This tool is split into two commands. Run one of:\n")
	fmt.Fprintf(os.Stderr, "  go run ./cmd/create-server <domain_name>   # nginx config + web directory\n")
	fmt.Fprintf(os.Stderr, "  go run ./cmd/create-db-user <domain_name>   # MySQL database and user\n")
	fmt.Fprintf(os.Stderr, "Example: go run ./cmd/create-server example.com\n")
	os.Exit(1)
}
