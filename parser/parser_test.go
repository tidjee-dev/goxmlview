package parser

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	goxmlview "github.com/tidjee-dev/goxmlview"
)

const testNS = "https://github.com/tidjee-dev/goxmlview"

func testConfig() goxmlview.Config {
	return goxmlview.DefaultConfig()
}

func validDoc() string {
	return `<view xmlns="` + testNS + `" version="1" id="contacts.list" type="list">` + "\n" +
		`  <flex direction="vertical" gap="4"/>` + "\n" +
		`</view>`
}

func mustParse(t *testing.T, s string) {
	t.Helper()
	if _, err := ParseString(s, testConfig()); err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
}

func mustFail(t *testing.T, s string, cfg goxmlview.Config, substr string) *goxmlview.Error {
	t.Helper()
	_, err := ParseString(s, cfg)
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", substr)
	}
	if !strings.Contains(err.Error(), substr) {
		t.Fatalf("error %q does not contain %q", err.Error(), substr)
	}
	var target *goxmlview.Error
	if !errors.As(err, &target) {
		t.Fatalf("error is %T, want *goxmlview.Error", err)
	}
	return target
}

func TestParseMinimalValid(t *testing.T) {
	doc, err := ParseString(validDoc(), testConfig())
	if err != nil {
		t.Fatalf("ParseString: %v", err)
	}
	if doc.View.ID != "contacts.list" || doc.View.Type != "list" {
		t.Errorf("view = %+v", doc.View)
	}
	if doc.View.Line != 1 {
		t.Errorf("view line = %d, want 1", doc.View.Line)
	}
	root := doc.View.Root
	if root.Component != "flex" {
		t.Errorf("root = %q, want flex", root.Component)
	}
	if root.Line != 2 {
		t.Errorf("root line = %d, want 2", root.Line)
	}
	if root.Column != 3 {
		t.Errorf("root column = %d, want 3 (two-space indent)", root.Column)
	}
}

func TestParsePrefixedNamespace(t *testing.T) {
	s := `<gxv:view xmlns:gxv="` + testNS + `" version="1" id="a.b" type="generic"><gxv:flex/></gxv:view>`
	doc, err := ParseString(s, testConfig())
	if err != nil {
		t.Fatalf("prefixed namespace rejected: %v", err)
	}
	if doc.View.Root.Component != "flex" {
		t.Errorf("root = %q", doc.View.Root.Component)
	}
}

func TestParseWrongNamespace(t *testing.T) {
	s := `<view xmlns="http://example.com/other" version="1" id="a.b" type="generic"><flex/></view>`
	mustFail(t, s, testConfig(), "GXV")
}

func TestParseNotAView(t *testing.T) {
	mustFail(t, `<flex/>`, testConfig(), "GXV")
}

func TestParseTwoRoots(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><flex/><flex/></view>`
	mustFail(t, s, testConfig(), "exactly one root")
}

func TestParseNoRoot(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"></view>`
	mustFail(t, s, testConfig(), "exactly one root")
}

func TestParseTextContent(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><flex>hello</flex></view>`
	mustFail(t, s, testConfig(), "mixed text")
}

func TestParseDoctypeRejected(t *testing.T) {
	s := `<?xml version="1.0"?>` + "\n" +
		`<!DOCTYPE view [ <!ENTITY xxe SYSTEM "file:///etc/passwd"> ]>` + "\n" +
		`<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><flex/></view>`
	mustFail(t, s, testConfig(), "DOCTYPE")
}

func TestParseProcInstRejected(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><?php echo ?><flex/></view>`
	mustFail(t, s, testConfig(), "processing instructions")
}

func TestParseBadVersion(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="2" id="a.b" type="generic"><flex/></view>`
	mustFail(t, s, testConfig(), "unsupported version")
}

func TestParseMissingID(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" type="generic"><flex/></view>`
	mustFail(t, s, testConfig(), `"id"`)
}

func TestParseOversized(t *testing.T) {
	cfg := testConfig()
	cfg.MaxDocumentSize = 64
	mustFail(t, validDoc(), cfg, "exceeds")
}

func TestParseDepthExceeded(t *testing.T) {
	cfg := testConfig()
	cfg.MaxNestingDepth = 3
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><flex><flex><flex/></flex></flex></view>`
	mustFail(t, s, cfg, "nesting depth")
}

func TestParseEmpty(t *testing.T) {
	mustFail(t, ``, testConfig(), "empty document")
}

func TestParseFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "view.xml")
	if err := os.WriteFile(path, []byte(validDoc()), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := ParseFile(path, testConfig())
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	if doc.View.ID != "contacts.list" {
		t.Errorf("ID = %q", doc.View.ID)
	}
}

func TestParseFileMissing(t *testing.T) {
	_, err := ParseFile(filepath.Join(t.TempDir(), "nope.xml"), testConfig())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var target *goxmlview.Error
	if !errors.As(err, &target) {
		t.Fatalf("error is %T", err)
	}
	if target.File == "" {
		t.Error("missing File on file-open error")
	}
}

func TestParseFileStampsName(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.xml")
	os.WriteFile(path, []byte(`<view/>`), 0o644)
	_, err := ParseFile(path, testConfig())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var target *goxmlview.Error
	if !errors.As(err, &target) {
		t.Fatalf("error is %T", err)
	}
	if target.File != path {
		t.Errorf("File = %q, want %q", target.File, path)
	}
}

func TestParseCommentIgnored(t *testing.T) {
	s := `<view xmlns="` + testNS + `" version="1" id="a.b" type="generic"><!-- hi --><flex/><!-- bye --></view>`
	mustParse(t, s)
}
