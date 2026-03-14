package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/term"

	"server_tool/internal/util"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s domain_name\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s example.com\n", os.Args[0])
		os.Exit(1)
	}
	domain := os.Args[1]

	dbPassword, err := util.SecureRandBase64(16)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to generate password: %v\n", err)
		os.Exit(1)
	}
	dbName := util.DomainToDBName(domain)
	dbUser := dbName + "_user"

	// Prompt for MySQL root password
	fmt.Print("Enter MySQL root password: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read password: %v\n", err)
		os.Exit(1)
	}
	mysqlRootPassword := strings.TrimSpace(string(password))

	// Run MySQL: create database and user
	mysqlScript := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS %s;\nCREATE USER IF NOT EXISTS '%s'@'localhost' IDENTIFIED BY '%s';\nGRANT ALL PRIVILEGES ON %s.* TO '%s'@'localhost';\nFLUSH PRIVILEGES;\n",
		dbName, dbUser, dbPassword, dbName, dbUser,
	)
	cmd := exec.Command("mysql", "-u", "root")
	cmd.Stdin = strings.NewReader(mysqlScript)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "MYSQL_PWD="+mysqlRootPassword)
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "MySQL failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Database created successfully.")
	fmt.Println("Database Name:", dbName)
	fmt.Println("Database User:", dbUser)
	fmt.Println("Database Password:", dbPassword)
	fmt.Println("Please save these credentials in a secure location!")
}
