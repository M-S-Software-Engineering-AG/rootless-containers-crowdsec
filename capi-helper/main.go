package main

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"strings"
	"syscall"
)

const cscli = "/usr/local/bin/cscli"

const usage = "usage: capi-helper create-credentials-file|register-capi <credentials path>"

func main() {
	log.SetFlags(0)

	if len(os.Args) != 3 {
		log.Fatal(usage)
	}
	path := os.Args[2]

	switch os.Args[1] {
	case "create-credentials-file":
		if err := createCredentialsFile(path); err != nil {
			log.Fatal(err)
		}
	case "register-capi":
		registerCAPI(path)
	default:
		log.Fatal(usage)
	}
}

// createCredentialsFile creates an empty credentials file if none exists and
// never touches an existing one. Every cscli call fails when credentials_path
// is missing, which is what a fresh bind mount over /etc/crowdsec/capi hides;
// an empty file means "not registered".
func createCredentialsFile(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return f.Close()
}

func registerCAPI(path string) {
	if isRegistered(path) {
		log.Printf("CAPI already registered in %s, skipping", path)
		return
	}

	argv := []string{cscli, "capi", "register", "-f", path}
	if err := syscall.Exec(cscli, argv, os.Environ()); err != nil {
		log.Fatalf("exec %s: %v", cscli, err)
	}
}

// isRegistered reports whether path already holds CAPI credentials. Upstream
// ships this file empty (just url, or nothing), so a plain existence check would
// always skip; registration is done exactly when there is no non-empty login.
func isRegistered(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "login:") && strings.TrimSpace(line[len("login:"):]) != "" {
			return true
		}
	}
	return false
}
