package main

import (
	"fmt"
	"os"
	"os/exec"
	"text/template"

	"server_tool/nginx"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s domain_name\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s example.com\n", os.Args[0])
		os.Exit(1)
	}
	domain := os.Args[1]

	confFile := "/etc/nginx/sites-available/" + domain + ".conf"

	// Write nginx config (uses php.conf.tmpl; switch to nextjs.conf.tmpl for Next.js)
	t, err := template.ParseFS(nginx.Defs, "php.conf.tmpl")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Template parse error: %v\n", err)
		os.Exit(1)
	}
	f, err := os.Create(confFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot create %s: %v\n", confFile, err)
		os.Exit(1)
	}
	err = t.Execute(f, struct{ Domain string }{Domain: domain})
	f.Close()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write config: %v\n", err)
		os.Exit(1)
	}
	if err := os.Chmod(confFile, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: chmod %s: %v\n", confFile, err)
	}

	// Create web directory
	webRoot := "/var/www/www." + domain
	for _, cmdLine := range [][]string{
		{"mkdir", "-p", webRoot},
		{"chown", "-R", "mark:mark", webRoot},
		{"chmod", "-R", "744", webRoot},
	} {
		cmd := exec.Command("sudo", cmdLine...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed %v: %v\n", cmdLine, err)
			os.Exit(1)
		}
	}

	fmt.Println("Virtual host configuration created at", confFile)
	fmt.Println("Next steps:")
	fmt.Println("1. Create symbolic link: sudo ln -s", confFile, "/etc/nginx/sites-enabled/")
	fmt.Println("2. Test nginx configuration: sudo nginx -t")
	fmt.Println("3. Reload nginx: sudo systemctl reload nginx")
	fmt.Println("4. Run certbot to configure SSL")
	fmt.Println("5. Point DNS records to 173.22.163.66")
}
