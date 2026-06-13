package flagfile

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

func writeTempFlagFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "flagfile")
	err := os.WriteFile(path, []byte(content), 0600)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func newFS() *flag.FlagSet {
	return flag.NewFlagSet("test", flag.ContinueOnError)
}

func TestParseFlagSetDoubleDash(t *testing.T) {
	fs := newFS()
	val := fs.String("foo", "", "")
	path := writeTempFlagFile(t, "--foo=bar\n")
	if err := ParseFlagSet(fs, path); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *val != "bar" {
		t.Errorf("foo = %q, want %q", *val, "bar")
	}
}

func TestParseFlagSetSingleDash(t *testing.T) {
	fs := newFS()
	val := fs.String("foo", "", "")
	path := writeTempFlagFile(t, "-foo=bar\n")
	if err := ParseFlagSet(fs, path); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *val != "bar" {
		t.Errorf("foo = %q, want %q", *val, "bar")
	}
}

func TestParseFlagSetMultipleFlags(t *testing.T) {
	fs := newFS()
	a := fs.String("alpha", "", "")
	b := fs.String("beta", "", "")
	path := writeTempFlagFile(t, "--alpha=one\n--beta=two\n")
	if err := ParseFlagSet(fs, path); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *a != "one" {
		t.Errorf("alpha = %q, want %q", *a, "one")
	}
	if *b != "two" {
		t.Errorf("beta = %q, want %q", *b, "two")
	}
}

func TestParseFlagSetSkipsCommentsAndBlankLines(t *testing.T) {
	fs := newFS()
	val := fs.String("foo", "default", "")
	path := writeTempFlagFile(t, "# this is a comment\n\n--foo=bar\n\n# another comment\n")
	if err := ParseFlagSet(fs, path); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *val != "bar" {
		t.Errorf("foo = %q, want %q", *val, "bar")
	}
}

func TestParseFlagSetMissingFileIsIgnored(t *testing.T) {
	fs := newFS()
	if err := ParseFlagSet(fs, "/nonexistent/path/flagfile.conf"); err != nil {
		t.Errorf("unexpected error for missing file: %v", err)
	}
}

func TestParseFlagSetErrorOnMissingPrefix(t *testing.T) {
	fs := newFS()
	fs.String("foo", "", "")
	path := writeTempFlagFile(t, "foo=bar\n")
	if err := ParseFlagSet(fs, path); err == nil {
		t.Error("expected error for line without - or -- prefix")
	}
}

func TestParseFlagSetErrorOnMissingEquals(t *testing.T) {
	fs := newFS()
	fs.String("foo", "", "")
	path := writeTempFlagFile(t, "--foo\n")
	if err := ParseFlagSet(fs, path); err == nil {
		t.Error("expected error for flag definition missing =")
	}
}
