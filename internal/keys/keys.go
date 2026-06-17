package keys

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type DoctorResult struct {
	Path             string
	OK               bool
	Message          string
	ConvertedFromPPK bool
}

func ListAgentKeys() (string, error) {
	cmd := exec.Command("ssh-add", "-l")
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		if strings.Contains(text, "The agent has no identities") {
			return "(no keys loaded)", nil
		}
		if strings.Contains(text, "Could not open a connection to your authentication agent") {
			return "", fmt.Errorf("ssh agent unavailable (check SSH_AUTH_SOCK)")
		}
		if text == "" {
			text = err.Error()
		}
		return "", fmt.Errorf("could not list agent keys: %s", text)
	}
	if text == "" {
		return "(no keys loaded)", nil
	}
	return text, nil
}

func AddToAgent(path string) (string, error) {
	expanded, err := expandPath(path)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(expanded); err != nil {
		return "", fmt.Errorf("key file not found: %s", expanded)
	}

	cmd := exec.Command("ssh-add", expanded)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		if strings.Contains(text, "Could not open a connection to your authentication agent") {
			return "", fmt.Errorf("ssh agent unavailable (check SSH_AUTH_SOCK)")
		}
		if text == "" {
			text = err.Error()
		}
		return "", fmt.Errorf("could not add key: %s", text)
	}

	if text == "" {
		text = fmt.Sprintf("Added key: %s", expanded)
	}
	return text, nil
}

func Doctor(path string) (*DoctorResult, error) {
	expanded, err := expandPath(path)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(expanded); err != nil {
		return nil, fmt.Errorf("key file not found: %s", expanded)
	}

	content, err := os.ReadFile(expanded)
	if err != nil {
		return nil, err
	}

	converted := false
	workingPath := expanded
	if strings.Contains(string(content), "PuTTY-User-Key-File") {
		converted = true
		workingPath, err = convertPPK(expanded)
		if err != nil {
			return nil, err
		}
	}

	if err := fixLineEndings(workingPath); err != nil {
		return nil, err
	}
	if err := setPrivateKeyPermissions(workingPath); err != nil {
		return nil, err
	}
	if err := validateKey(workingPath); err != nil {
		return nil, err
	}

	msg := "Fixed permissions and validated key."
	if converted {
		msg = "Converted PuTTY key, fixed permissions, and validated."
	}

	return &DoctorResult{
		Path:             workingPath,
		OK:               true,
		Message:          msg,
		ConvertedFromPPK: converted,
	}, nil
}

func expandPath(path string) (string, error) {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("could not resolve home directory: %w", err)
		}
		return filepath.Join(home, rest), nil
	}
	return filepath.Clean(path), nil
}

func convertPPK(ppkPath string) (string, error) {
	outputPath := strings.TrimSuffix(ppkPath, filepath.Ext(ppkPath)) + ".openssh"
	cmd := exec.Command("ssh-keygen", "-i", "-f", ppkPath)
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("could not convert PuTTY key: %s", strings.TrimSpace(string(exit.Stderr)))
		}
		return "", fmt.Errorf("failed to run ssh-keygen: %w", err)
	}
	if err := os.WriteFile(outputPath, out, 0o600); err != nil {
		return "", err
	}
	return outputPath, nil
}

func fixLineEndings(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if strings.Contains(string(content), "\r\n") {
		normalized := strings.ReplaceAll(string(content), "\r\n", "\n")
		return os.WriteFile(path, []byte(normalized), 0o600)
	}
	return nil
}

func setPrivateKeyPermissions(path string) error {
	return os.Chmod(path, 0o600)
}

func validateKey(path string) error {
	cmd := exec.Command("ssh-keygen", "-y", "-f", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("key validation failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
