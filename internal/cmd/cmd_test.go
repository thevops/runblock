package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

const exampleFile = "../../example/example.md"

// runCmd executes sub under a root command providing the persistent --file
// flag, and returns everything written to os.Stdout.
func runCmd(t *testing.T, sub *cobra.Command, args ...string) string {
	t.Helper()
	root := &cobra.Command{Use: "runblock", SilenceUsage: true}
	root.PersistentFlags().StringP("file", "f", "", "")
	root.AddCommand(sub)

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()

	root.SetArgs(args)
	err = root.Execute()
	os.Stdout = old
	w.Close()
	out := <-done
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	return out
}

func TestList(t *testing.T) {
	out := runCmd(t, ListCmd(), "list", "-f", exampleFile)
	want := "test1 - This is test 1\ntest2 - This is test 2\ntest4 - This is test 4\n" +
		"test5 - This is test 5\ntest6 - This is test 6\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestListWithoutDescription(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.md")
	os.WriteFile(p, []byte("```bash {\"name\": \"solo\"}\necho\n```\n"), 0o644)
	if out := runCmd(t, ListCmd(), "list", "-f", p); out != "solo\n" {
		t.Errorf("got %q", out)
	}
}

func TestPrint(t *testing.T) {
	out := runCmd(t, PrintCmd(), "print", "-f", exampleFile, "-n", "test1")
	if want := "echo \"Hello test1\"\n"; out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestPrintDetails(t *testing.T) {
	out := runCmd(t, PrintCmd(), "print", "-f", exampleFile, "-n", "test1", "--details")
	want := "Name: test1\nLanguage: bash\nDescription: This is test 1\n---\necho \"Hello test1\"\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestExec(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.md")
	os.WriteFile(p, []byte("```sh {\"name\": \"hi\"}\necho from-exec\n```\n"), 0o644)
	out := runCmd(t, ExecCmd(), "exec", "-f", p, "-n", "hi")
	if strings.TrimSpace(out) != "from-exec" {
		t.Errorf("got %q", out)
	}
}
