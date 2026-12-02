package helper

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestParseFileID(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "bare ID", input: "1AbC-d_9", want: "1AbC-d_9"},
		{name: "bare ID with spaces", input: "  1AbC  ", want: "1AbC"},
		{name: "document URL", input: "https://docs.google.com/document/d/1AbC-d_9/edit?tab=t.0", want: "1AbC-d_9"},
		{name: "spreadsheet URL", input: "https://docs.google.com/spreadsheets/d/1XyZ/edit#gid=0", want: "1XyZ"},
		{name: "account-scoped URL", input: "https://docs.google.com/document/u/1/d/1AbC/edit", want: "1AbC"},
		{name: "drive file URL", input: "https://drive.google.com/file/d/1AbC/view", want: "1AbC"},
		{name: "open URL", input: "https://drive.google.com/open?id=1AbC", want: "1AbC"},
		{name: "empty", input: "", wantErr: true},
		{name: "invalid ID", input: "abc/def", wantErr: true},
		{name: "URL without ID", input: "https://docs.google.com/document/", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseFileID(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseFileID(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseFileID(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestLooksLikeFileReference(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{input: "https://docs.google.com/spreadsheets/d/1XyZ", want: true},
		{input: "https://drive.google.com/open?id=1AbC", want: true},
		{input: "https://example.com/", want: false},
		{input: "exports", want: false},
		{input: ".", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := LooksLikeFileReference(tt.input); got != tt.want {
				t.Errorf("LooksLikeFileReference(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestSanitizeFileName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "Meeting notes", want: "Meeting_notes"},
		{input: "Q1/Q2 plan: draft?", want: "Q1Q2_plan_draft"},
		{input: "a\tb\nc", want: "a_b_c"},
		{input: "..hidden", want: "hidden"},
		{input: "日本語 メモ", want: "日本語_メモ"},
		{input: "", want: "untitled"},
		{input: "/:*", want: "untitled"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := SanitizeFileName(tt.input); got != tt.want {
				t.Errorf("SanitizeFileName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestWriteCSV(t *testing.T) {
	tests := []struct {
		name string
		rows [][]string
		want string
	}{
		{name: "empty", rows: nil, want: ""},
		{name: "padding", rows: [][]string{{"a", "b", "c"}, {"1"}, {}}, want: "a,b,c\n1,,\n,,\n"},
		{name: "quoting", rows: [][]string{{"x,y", `say "hi"`}}, want: "\"x,y\",\"say \"\"hi\"\"\"\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := WriteCSV(&buf, tt.rows); err != nil {
				t.Fatalf("WriteCSV() error = %v", err)
			}
			if buf.String() != tt.want {
				t.Errorf("WriteCSV() = %q, want %q", buf.String(), tt.want)
			}
		})
	}
}

func writeString(s string) func(io.Writer) error {
	return func(w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	}
}

func TestWriteNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.md")

	if err := WriteNewFile(path, writeString("first")); err != nil {
		t.Fatalf("WriteNewFile() error = %v", err)
	}

	err := WriteNewFile(path, writeString("second"))
	if !errors.Is(err, ErrFileExists) {
		t.Fatalf("WriteNewFile() on existing file error = %v, want ErrFileExists", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "first" {
		t.Errorf("content = %q, want %q (existing file must not be overwritten)", content, "first")
	}
}

func TestWriteNewFileRemovesFileOnFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.md")

	err := WriteNewFile(path, func(io.Writer) error { return errors.New("boom") })
	if err == nil {
		t.Fatal("WriteNewFile() error = nil, want error")
	}
	if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("file still exists after failed write: %v", statErr)
	}
}

func TestWriteOutputStdout(t *testing.T) {
	var buf bytes.Buffer
	path, err := WriteOutput(StdoutOutputDir, "ignored.md", &buf, writeString("hello"))
	if err != nil {
		t.Fatalf("WriteOutput() error = %v", err)
	}
	if path != StdoutOutputDir || buf.String() != "hello" {
		t.Errorf("WriteOutput() = %q, stdout %q", path, buf.String())
	}
}

func TestWriteOutputDirectory(t *testing.T) {
	dir := t.TempDir()
	path, err := WriteOutput(dir, "a.csv", io.Discard, writeString("x"))
	if err != nil {
		t.Fatalf("WriteOutput() error = %v", err)
	}
	if path != filepath.Join(dir, "a.csv") {
		t.Errorf("WriteOutput() path = %q", path)
	}
}
