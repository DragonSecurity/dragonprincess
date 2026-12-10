package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTemp(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "post.md")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadPostFile(t *testing.T) {
	in, err := readPostFile(writeTemp(t, "---\nslug: a-post\ntitle: Title: with colon\nsummary: S\ntags: omada, networking\n---\n# Body\n"))
	if err != nil {
		t.Fatal(err)
	}
	if in.Slug != "a-post" || in.Title != "Title: with colon" || len(in.Tags) != 2 || in.BodyMD != "# Body\n" {
		t.Fatalf("parsed %+v", in)
	}
}

func TestReadPostFileRejects(t *testing.T) {
	for name, src := range map[string]string{
		"no front matter": "# Body",
		"unclosed":        "---\nslug: a\n",
		"bad slug":        "---\nslug: Not A Slug\ntitle: T\n---\nx",
		"no title":        "---\nslug: a\n---\nx",
		"unknown key":     "---\nslug: a\ntitle: T\nstatus: published\n---\nx",
		"too many tags":   "---\nslug: a\ntitle: T\ntags: " + strings.Repeat("t,", 13) + "\n---\nx",
	} {
		if _, err := readPostFile(writeTemp(t, src)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestReadyURL(t *testing.T) {
	for addr, want := range map[string]string{
		":8080":          "http://127.0.0.1:8080/readyz",
		"0.0.0.0:9000":   "http://127.0.0.1:9000/readyz",
		"[::]:8080":      "http://[::1]:8080/readyz",
		"127.0.0.1:8099": "http://127.0.0.1:8099/readyz",
	} {
		if got, err := readyURL(addr); err != nil || got != want {
			t.Errorf("%s: got %q, %v", addr, got, err)
		}
	}
	if _, err := readyURL("8080"); err == nil {
		t.Error("accepted an address without a port")
	}
}
