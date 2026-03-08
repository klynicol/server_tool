package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"text/template"

	"golang.org/x/term"
)

const nginxTmpl = `server {
    listen 80;
    listen [::]:80;
    server_name {{.Domain}} www.{{.Domain}};
    return 301 https://{{.Domain}}$request_uri;
}

server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;

    server_name {{.Domain}} www.{{.Domain}};

    root /var/www/www.{{.Domain}}/current/public;

    # Add index.php to the list if you are using PHP
    index index.html index.htm index.php;

    location / {
        # First attempt to serve request as file, then
        # as directory, then fall back to displaying a 404.
        try_files $uri $uri/ /index.php$is_args$args;
    }

    # pass PHP scripts to FastCGI server
    location ~ \.php$ {
        include snippets/fastcgi-php.conf;
        fastcgi_pass unix:/run/php/php8.2-fpm.sock;
        fastcgi_param SCRIPT_FILENAME $realpath_root$fastcgi_script_name;
    }

    # Necessary for Let's Encrypt Domain Name ownership validation
    location ~ /.well-known {
        allow all;
    }

    # deny access to .htaccess files, if Apache's document root
    # concurs with nginx's one
    location ~ /\. {
        deny all;
    }

    fastcgi_read_timeout 600;
}
`

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s domain_name\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s example.com\n", os.Args[0])
		os.Exit(1)
	}
	domain := os.Args[1]

	confFile := "/etc/nginx/sites-available/" + domain + ".conf"
	dbPassword, err := secureRandBase64(16)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to generate password: %v\n", err)
		os.Exit(1)
	}
	dbName := domainToDBName(domain)
	dbUser := dbName + "_user"

	// Write nginx config
	t, err := template.New("nginx").Parse(nginxTmpl)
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

	// Prompt for MySQL root password
	fmt.Print("Enter MySQL root password: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read password: %v\n", err)
		os.Exit(1)
	}
	mysqlRootPassword := strings.TrimSpace(string(password))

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

	fmt.Println("Virtual host configuration created at", confFile)
	fmt.Println("Next steps:")
	fmt.Println("1. Create symbolic link: sudo ln -s", confFile, "/etc/nginx/sites-enabled/")
	fmt.Println("2. Test nginx configuration: sudo nginx -t")
	fmt.Println("3. Reload nginx: sudo systemctl reload nginx")
	fmt.Println("4. Run certbot to configure SSL")
	fmt.Println("5. Point DNS records to 173.22.163.66")
	fmt.Println("Database Information:")
	fmt.Println("Database Name:", dbName)
	fmt.Println("Database User:", dbUser)
	fmt.Println("Database Password:", dbPassword)
	fmt.Println("Please save these credentials in a secure location!")
}

func secureRandBase64(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

func domainToDBName(domain string) string {
	re := regexp.MustCompile(`[.-]`)
	return re.ReplaceAllString(domain, "")
}
