package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

type Connection struct {
	Name           string
	HostName       string
	User           string
	Port           uint16
	IdentityFile   string
	ForwardAgent   bool
	IdentitiesOnly bool
}

func ConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not resolve home directory: %w", err)
	}
	return filepath.Join(home, ".ssh", "config"), nil
}

func ListConnections() ([]Connection, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return ParseConfig(string(data)), nil
}

func ParseConfig(content string) []Connection {
	var connections []Connection
	var currentNames []string
	var current *Connection

	flush := func() {
		if current != nil {
			connections = append(connections, *current)
			current = nil
		}
	}

	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			flush()
			if rest, ok := strings.CutPrefix(trimmed, "Host "); ok {
				currentNames = splitSSHWords(rest)
			} else {
				currentNames = nil
			}
			continue
		}

		if len(currentNames) == 0 {
			continue
		}

		if current == nil {
			current = &Connection{Name: currentNames[0]}
		}

		parts := strings.Fields(trimmed)
		if len(parts) < 2 {
			continue
		}
		key, value := parts[0], strings.Join(parts[1:], " ")

		switch key {
		case "HostName":
			current.HostName = value
		case "User":
			current.User = value
		case "Port":
			var port uint16
			if _, err := fmt.Sscanf(value, "%d", &port); err == nil {
				current.Port = port
			}
		case "IdentityFile":
			current.IdentityFile = ExpandTilde(value)
		case "ForwardAgent":
			current.ForwardAgent = strings.EqualFold(value, "yes")
		case "IdentitiesOnly":
			current.IdentitiesOnly = strings.EqualFold(value, "yes")
		}
	}

	flush()

	var filtered []Connection
	for _, c := range connections {
		if c.Name != "" && c.HostName != "" {
			filtered = append(filtered, c)
		}
	}
	return filtered
}

func SaveConnection(conn Connection, replaceName string) error {
	name := strings.TrimSpace(conn.Name)
	host := strings.TrimSpace(conn.HostName)
	if name == "" {
		return fmt.Errorf("connection name is required")
	}
	if host == "" {
		return fmt.Errorf("host is required")
	}
	conn.Name = name
	conn.HostName = host

	path, err := ConfigPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	content := ""
	if data, err := os.ReadFile(path); err == nil {
		content = string(data)
	}

	replaceName = strings.TrimSpace(replaceName)
	if replaceName == "" {
		replaceName = conn.Name
	}
	content = RemoveHostBlock(content, replaceName)
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if content != "" {
		content += "\n"
	}
	content += FormatConnection(conn) + "\n"

	if _, err := os.Stat(path); err == nil {
		_ = copyFile(path, path+".bak")
	}

	return os.WriteFile(path, []byte(content), 0o600)
}

func DeleteConnection(name string) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	updated := RemoveHostBlock(string(data), name)
	if _, err := os.Stat(path); err == nil {
		_ = copyFile(path, path+".bak")
	}
	return os.WriteFile(path, []byte(updated), 0o600)
}

func FormatConnection(conn Connection) string {
	lines := []string{fmt.Sprintf("Host %s", formatHostName(conn.Name))}
	lines = append(lines, fmt.Sprintf("    HostName %s", conn.HostName))

	if conn.User != "" {
		lines = append(lines, fmt.Sprintf("    User %s", conn.User))
	}
	if conn.Port != 0 && conn.Port != 22 {
		lines = append(lines, fmt.Sprintf("    Port %d", conn.Port))
	}
	if conn.IdentityFile != "" {
		lines = append(lines, fmt.Sprintf("    IdentityFile %s", CollapseTilde(conn.IdentityFile)))
	}
	if conn.IdentitiesOnly {
		lines = append(lines, "    IdentitiesOnly yes")
	}
	if conn.ForwardAgent {
		lines = append(lines, "    ForwardAgent yes")
	}
	return strings.Join(lines, "\n")
}

func RemoveHostBlock(content, hostName string) string {
	var result strings.Builder
	skip := false

	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)

		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			if rest, ok := strings.CutPrefix(trimmed, "Host "); ok {
				names := splitSSHWords(rest)
				skip = false
				for _, n := range names {
					if n == hostName {
						skip = true
						break
					}
				}
				if !skip {
					if result.Len() > 0 {
						result.WriteByte('\n')
					}
					result.WriteString(line)
				}
				continue
			}
		}

		if !skip {
			if result.Len() > 0 {
				result.WriteByte('\n')
			}
			result.WriteString(line)
		}
	}

	trimmed := strings.TrimSpace(result.String())
	if trimmed == "" {
		return ""
	}
	return trimmed + "\n"
}

func ExpandTilde(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, rest)
	}
	return path
}

func CollapseTilde(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if strings.HasPrefix(path, home) {
		return strings.Replace(path, home, "~", 1)
	}
	return path
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o600)
}

func formatHostName(name string) string {
	if strings.IndexFunc(name, unicode.IsSpace) == -1 {
		return name
	}
	escaped := strings.ReplaceAll(name, `\\`, `\\\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\\"`)
	return `"` + escaped + `"`
}

func splitSSHWords(s string) []string {
	var words []string
	var b strings.Builder
	var quote rune
	escaped := false

	flush := func() {
		if b.Len() > 0 {
			words = append(words, b.String())
			b.Reset()
		}
	}

	for _, r := range s {
		if escaped {
			b.WriteRune(r)
			escaped = false
			continue
		}

		if r == '\\' {
			escaped = true
			continue
		}

		if quote != 0 {
			if r == quote {
				quote = 0
				continue
			}
			b.WriteRune(r)
			continue
		}

		if r == '"' || r == '\'' {
			quote = r
			continue
		}

		if unicode.IsSpace(r) {
			flush()
			continue
		}

		b.WriteRune(r)
	}

	flush()
	return words
}
