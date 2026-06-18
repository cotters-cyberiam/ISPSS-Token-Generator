package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"ispss-token/console"
	"ispss-token/ispss"
)

func main() {
	tenantURL, username, asPassSession, pcloudBaseURL := parseArgs()

	if tenantURL == "" {
		fmt.Print("Tenant URL: ")
		fmt.Scanln(&tenantURL)
	}
	if username == "" {
		fmt.Print("Username: ")
		fmt.Scanln(&username)
	}

	tenantURL = strings.TrimRight(tenantURL, "/")

	client := &http.Client{}
	con := &console.ConsoleUI{}
	service := ispss.NewAuthService(client, con, tenantURL)

	con.WriteMessage("Authenticating...")

	result, err := service.Authenticate(username, asPassSession, pcloudBaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%sError: %v%s\n", con.Red(), err, con.Reset())
		os.Exit(1)
	}

	con.WriteSuccess(result)
}

func parseArgs() (tenantURL, username string, asPassSession bool, pcloudBaseURL string) {
	args := os.Args[1:]

	for i := 0; i < len(args); i++ {
		arg := args[i]

		switch {
		case strings.HasPrefix(arg, "--tenant-url="):
			tenantURL = strings.TrimPrefix(arg, "--tenant-url=")
		case arg == "--tenant-url" && i+1 < len(args):
			i++
			tenantURL = args[i]

		case strings.HasPrefix(arg, "--username="):
			username = strings.TrimPrefix(arg, "--username=")
		case arg == "--username" && i+1 < len(args):
			i++
			username = args[i]

		case arg == "--as-passession":
			asPassSession = true

		case strings.HasPrefix(arg, "--pcloud-base-url="):
			pcloudBaseURL = strings.TrimPrefix(arg, "--pcloud-base-url=")
		case arg == "--pcloud-base-url" && i+1 < len(args):
			i++
			pcloudBaseURL = args[i]
		}
	}

	return
}
