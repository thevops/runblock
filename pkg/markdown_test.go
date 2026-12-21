package pkg

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadNamedCodeBlocks(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []NamedCodeBlock
	}{
		{
			name:    "block with a name",
			content: "```bash {\"name\": \"hello\", \"description\": \"Say hi\"}\necho hi\n```\n",
			want: []NamedCodeBlock{
				{Attributes: NamedCodeBlockAttribute{Name: "hello", Description: "Say hi"}, Content: "echo hi\n", Language: "bash"},
			},
		},
		{
			name:    "block without description",
			content: "```sh {\"name\": \"x\"}\nls\n```\n",
			want: []NamedCodeBlock{
				{Attributes: NamedCodeBlockAttribute{Name: "x"}, Content: "ls\n", Language: "sh"},
			},
		},
		{
			name:    "block without attributes is skipped",
			content: "```bash\necho hi\n```\n",
			want:    nil,
		},
		{
			name:    "block without language is skipped",
			content: "```\necho hi\n```\n",
			want:    nil,
		},
		{
			name:    "empty block is skipped",
			content: "```bash {\"name\": \"empty\"}\n```\n",
			want:    nil,
		},
		{
			name: "several blocks are sorted by name",
			content: "```bash {\"name\": \"b\"}\necho b\n```\n\ntext\n\n" +
				"```bash {\"name\": \"a\"}\necho a\n```\n\n" +
				"```bash\nskipped\n```\n\n" +
				"```python {\"name\": \"c\"}\nprint('c')\n```\n",
			want: []NamedCodeBlock{
				{Attributes: NamedCodeBlockAttribute{Name: "a"}, Content: "echo a\n", Language: "bash"},
				{Attributes: NamedCodeBlockAttribute{Name: "b"}, Content: "echo b\n", Language: "bash"},
				{Attributes: NamedCodeBlockAttribute{Name: "c"}, Content: "print('c')\n", Language: "python"},
			},
		},
		{
			name:    "multi-line content",
			content: "```bash {\"name\": \"m\"}\necho 1\necho 2\n```\n",
			want: []NamedCodeBlock{
				{Attributes: NamedCodeBlockAttribute{Name: "m"}, Content: "echo 1\necho 2\n", Language: "bash"},
			},
		},
		{
			name:    "language info",
			content: "```python {\"name\": \"py\"}\nprint(1)\n```\n",
			want: []NamedCodeBlock{
				{Attributes: NamedCodeBlockAttribute{Name: "py"}, Content: "print(1)\n", Language: "python"},
			},
		},
		{
			name:    "description containing spaces",
			content: "```bash {\"name\": \"s\", \"description\": \"a b  c\"}\necho\n```\n",
			want: []NamedCodeBlock{
				{Attributes: NamedCodeBlockAttribute{Name: "s", Description: "a b  c"}, Content: "echo\n", Language: "bash"},
			},
		},
		{
			name:    "empty file",
			content: "",
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "test.md")
			if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			got, err := LoadNamedCodeBlocks(data)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// Current behavior: duplicate names are NOT rejected. LoadNamedCodeBlocks
// returns every block, while CreateNamedCodeBlockMap keeps a single entry per
// name (the last one in the sorted list wins).
func TestLoadNamedCodeBlocksDuplicateNames(t *testing.T) {
	content := "```bash {\"name\": \"dup\"}\necho first\n```\n\n```bash {\"name\": \"dup\"}\necho second\n```\n"
	got, err := LoadNamedCodeBlocks([]byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expected both duplicate blocks to be returned, got %d", len(got))
	}
	m := CreateNamedCodeBlockMap(got)
	if len(m) != 1 {
		t.Fatalf("expected 1 map entry, got %d", len(m))
	}
	if _, err := GetNamedCodeBlock(m, "dup"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGetNamedCodeBlockNotFound(t *testing.T) {
	m := CreateNamedCodeBlockMap(nil)
	if _, err := GetNamedCodeBlock(m, "nope"); err == nil {
		t.Error("expected error for missing block")
	}
}

// Reading a missing file is done by the callers (os.ReadFile); make sure the
// error surfaces and nothing is parsed.
func TestMissingFile(t *testing.T) {
	_, err := os.ReadFile(filepath.Join(t.TempDir(), "missing.md"))
	if !os.IsNotExist(err) {
		t.Errorf("expected not-exist error, got %v", err)
	}
}
