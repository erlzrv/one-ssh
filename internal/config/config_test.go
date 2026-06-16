package config

import (
	"strings"
	"testing"
)

func TestParseHostBlock(t *testing.T) {
	content := `
Host connection-alias
	HostName example.com
	User ssh-user
    Port 22
    IdentityFile ~/.ssh/key.pem
    ForwardAgent yes
`
	conns := ParseConfig(content)
	if len(conns) != 1 {
		t.Fatalf("expected 1 connection, got %d", len(conns))
	}
	c := conns[0]
	if c.Name != "connection-alias" {
		t.Errorf("name = %q, want connection-alias", c.Name)
	}
	if c.HostName != "example.com" {
		t.Errorf("hostName = %q", c.HostName)
	}
	if !c.ForwardAgent {
		t.Error("expected forward agent enabled")
	}
}

func TestRemoveHostBlock(t *testing.T) {
	content := "Host A\n    HostName host-a.example.invalid\n\nHost B\n    HostName host-b.example.invalid\n"
	updated := RemoveHostBlock(content, "A")
	if strings.Contains(updated, "Host A") {
		t.Error("Host A should be removed")
	}
	if !strings.Contains(updated, "Host B") {
		t.Error("Host B should remain")
	}
}

func TestParseQuotedHostAlias(t *testing.T) {
	content := `
Host "Project Bastion"
    HostName example.com
    User ssh-user
`
	conns := ParseConfig(content)
	if len(conns) != 1 {
		t.Fatalf("expected 1 connection, got %d", len(conns))
	}
	if conns[0].Name != "Project Bastion" {
		t.Fatalf("name = %q, want %q", conns[0].Name, "Project Bastion")
	}
}

func TestFormatConnectionQuotesHostAliasWithSpaces(t *testing.T) {
	formatted := FormatConnection(Connection{
		Name:     "Project Bastion",
		HostName: "example.com",
	})
	if !strings.Contains(formatted, `Host "Project Bastion"`) {
		t.Fatalf("formatted host line missing quotes:\n%s", formatted)
	}
}

func TestRemoveQuotedHostBlock(t *testing.T) {
	content := "Host \"Project Bastion\"\n    HostName host-a.example.invalid\n\nHost B\n    HostName host-b.example.invalid\n"
	updated := RemoveHostBlock(content, "Project Bastion")
	if strings.Contains(updated, "Project Bastion") {
		t.Error("quoted host block should be removed")
	}
	if !strings.Contains(updated, "Host B") {
		t.Error("Host B should remain")
	}
}
