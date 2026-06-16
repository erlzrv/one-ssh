package sshconnect

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func Connect(host string) error {
	fmt.Fprintf(os.Stderr, "Connecting to %s (Ctrl+C to cancel)...\n", host)
	cmd := exec.Command("ssh", "-o", "ConnectTimeout=10", host)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	var stderr bytes.Buffer
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderr)
	if err := cmd.Run(); err != nil {
		stderrText := strings.ToLower(stderr.String())
		if strings.Contains(stderrText, "timed out") || strings.Contains(stderrText, "operation timed out") {
			return fmt.Errorf("connection timed out (check host reachability, port 22, and security group rules)")
		}
		if strings.Contains(stderrText, "permission denied") {
			return fmt.Errorf("authentication failed (check ssh key path, key permissions, and username)")
		}
		if strings.Contains(stderrText, "no route to host") || strings.Contains(stderrText, "network is unreachable") {
			return fmt.Errorf("network unreachable (check VPN/network route and host IP)")
		}
		if strings.Contains(stderrText, "connection refused") {
			return fmt.Errorf("connection refused on port 22 (confirm sshd is running and security group rules allow access)")
		}
		if exit, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("ssh exited with code %d", exit.ExitCode())
		}
		return err
	}
	return nil
}
