package highlight_test

import (
	"testing"

	"github.com/jamestelfer/relic/internal/highlight"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestHighlight_KnownLanguage verifies that a known language produces non-empty HTML
// with Chroma token spans and that angle brackets in code are HTML-escaped.
func TestHighlight_KnownLanguage(t *testing.T) {
	code := `fmt.Println("<hello>")`
	out, err := highlight.Highlight(code, "go", "github")
	require.NoError(t, err)
	assert.NotEmpty(t, out)
	assert.NotContains(t, string(out), "<hello>", "angle brackets must be HTML-escaped")
	assert.Contains(t, string(out), `class="chroma"`)
	assert.Contains(t, string(out), `class="s"`, "string literal should receive Chroma token class")
}

func TestByFilename(t *testing.T) {
	tests := []struct {
		name            string
		filename        string
		code            string
		wantContains    []string
		wantNotContains []string
	}{
		{
			name:         "known extension highlights with chroma classes",
			filename:     "main.go",
			code:         "func main() {}\n",
			wantContains: []string{`class="chroma"`, `class="kd"`, "func"},
		},
		{
			name:            "unknown extension falls back to escaped pre code",
			filename:        "notes.xyzunknown",
			code:            "<tag>text</tag>",
			wantContains:    []string{"<pre><code>", "&lt;tag&gt;text&lt;/tag&gt;"},
			wantNotContains: []string{`class="chroma"`, "<tag>"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := highlight.ByFilename(tc.code, tc.filename)
			require.NoError(t, err)
			html := string(out)
			for _, want := range tc.wantContains {
				assert.Contains(t, html, want)
			}
			for _, unwanted := range tc.wantNotContains {
				assert.NotContains(t, html, unwanted)
			}
		})
	}
}

// TestHighlight_UnknownLanguage verifies that an empty or unknown language
// returns code wrapped in a plain <pre> without error.
func TestHighlight_UnknownLanguage(t *testing.T) {
	code := "some plain text content"
	out, err := highlight.Highlight(code, "", "github")
	require.NoError(t, err)
	assert.NotEmpty(t, out)
	assert.Contains(t, string(out), "<pre")
	assert.Contains(t, string(out), "some plain text content")
}

// TestHighlight_UnknownLanguageName verifies that an unrecognised language name
// falls back gracefully to a plain <pre> without error.
func TestHighlight_UnknownLanguageName(t *testing.T) {
	out, err := highlight.Highlight("hello world", "xyz_totally_unknown_language", "")
	require.NoError(t, err)
	assert.Contains(t, string(out), "<pre")
}

func TestStyle_LoadedFromEmbed(t *testing.T) {
	s := highlight.Style()
	require.NotNil(t, s, "style must load successfully")
	assert.Equal(t, "github", s.Name)
}

func TestHighlight_UserBashSession(t *testing.T) {
	out, err := highlight.Highlight("! echo hello\nhello\n", "userbashsession", "")
	require.NoError(t, err)
	html := string(out)
	assert.Contains(t, html, `class="chroma"`)
	assert.Contains(t, html, `class="gp"`, "prompt token should be styled")
	assert.Contains(t, html, `class="nb"`, "delegated bash builtin should be styled")
	assert.Contains(t, html, `class="go"`, "command output should be styled")
}

func TestDiff_AdditionsAndDeletions(t *testing.T) {
	old := "hello\nworld\n"
	new := "hello\nearth\n"
	out := highlight.Diff(old, new, "test.txt")
	require.NotEmpty(t, out)
	html := string(out)
	assert.Contains(t, html, `class="chroma"`)
	assert.Contains(t, html, `class="gd"`, "deleted line should use gd class")
	assert.Contains(t, html, `class="gi"`, "inserted line should use gi class")
	assert.Contains(t, html, "world")
	assert.Contains(t, html, "earth")
}

func TestDiff_IdenticalStrings(t *testing.T) {
	out := highlight.Diff("same\n", "same\n", "f.go")
	assert.Empty(t, out, "identical strings should produce empty output")
}

func TestDiff_PureAddition(t *testing.T) {
	out := highlight.Diff("", "new content\n", "f.go")
	require.NotEmpty(t, out)
	assert.Contains(t, string(out), "new content")
}

func TestDiff_PureDeletion(t *testing.T) {
	out := highlight.Diff("old content\n", "", "f.go")
	require.NotEmpty(t, out)
	assert.Contains(t, string(out), "old content")
}
