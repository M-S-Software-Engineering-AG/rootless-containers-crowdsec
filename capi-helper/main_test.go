package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsRegistered(t *testing.T) {
	dir := t.TempDir()

	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}

	if isRegistered(filepath.Join(dir, "missing.yaml")) {
		t.Fatal("missing file: want not registered")
	}
	if isRegistered(write("empty.yaml", "")) {
		t.Fatal("empty file: want not registered")
	}
	if isRegistered(write("nologin.yaml", "url: https://api.crowdsec.net/\n")) {
		t.Fatal("no login: want not registered")
	}
	if isRegistered(write("blank.yaml", "login:\npassword: x\n")) {
		t.Fatal("blank login: want not registered")
	}
	if !isRegistered(write("ok.yaml", "url: x\nlogin: machine-id\npassword: y\n")) {
		t.Fatal("real login: want registered")
	}
}

func TestCreateCredentialsFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "credentials.yaml")
	if err := createCredentialsFile(p); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(p); err != nil || len(b) != 0 {
		t.Fatalf("missing file: want empty file, got %q %v", b, err)
	}
	os.WriteFile(p, []byte("login: x\n"), 0o600)
	if err := createCredentialsFile(p); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "login: x\n" {
		t.Fatalf("existing file: want untouched, got %q", b)
	}
}
