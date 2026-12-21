package pkg

import (
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestExecEcho(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	// Exec uses the interpreter as file extension and command: "sh" works.
	Exec("sh", "echo hello-exec\n")
	os.Stdout = old
	w.Close()
	out, _ := io.ReadAll(r)
	if got := strings.TrimSpace(string(out)); got != "hello-exec" {
		t.Errorf("got %q, want %q", got, "hello-exec")
	}
}

// Exec calls log.Fatalf on failure, which exits the process, so run it in a
// subprocess.
func TestExecFailingCommand(t *testing.T) {
	if os.Getenv("RUNBLOCK_TEST_FAIL") == "1" {
		Exec("sh", "exit 3\n")
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestExecFailingCommand$")
	cmd.Env = append(os.Environ(), "RUNBLOCK_TEST_FAIL=1")
	out, err := cmd.CombinedOutput()
	ee, ok := err.(*exec.ExitError)
	if !ok || ee.ExitCode() == 0 {
		t.Fatalf("expected non-zero exit, got err=%v out=%s", err, out)
	}
	if !strings.Contains(string(out), "Failed to execute code block") {
		t.Errorf("unexpected output: %s", out)
	}
}
