package markdown

import (
	"strings"
	"testing"
)

func TestCallout(t *testing.T) {
	got := Render("> [!WARNING]\n> Never reserve inside the **pool**.\n\n> plain quote")
	for _, want := range []string{
		`<blockquote class="callout callout-warning">`,
		`<p class="callout-title">Watch out</p>`,
		`Never reserve inside the <strong>pool</strong>.`,
		"<blockquote>\n<p>plain quote</p>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "[!WARNING]") {
		t.Errorf("marker leaked:\n%s", got)
	}
}

func TestCalloutMarkerOnly(t *testing.T) {
	got := Render("> [!TIP]")
	if !strings.Contains(got, `<p class="callout-title">Tip</p>`) {
		t.Errorf("got:\n%s", got)
	}
}

func TestTaskList(t *testing.T) {
	got := Render("- [x] done\n- [ ] todo")
	if !strings.Contains(got, `<input checked="" disabled="" type="checkbox"`) ||
		!strings.Contains(got, `<input disabled="" type="checkbox"`) {
		t.Errorf("checkboxes stripped:\n%s", got)
	}
}

func TestStillSanitizes(t *testing.T) {
	got := Render("> [!NOTE]\n> <script>alert(1)</script><input type=\"text\" onfocus=\"x()\">")
	if strings.Contains(got, "<script") || strings.Contains(got, "onfocus") || strings.Contains(got, `type="text"`) {
		t.Errorf("unsafe output:\n%s", got)
	}
}
