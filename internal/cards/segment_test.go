package cards

import "testing"

func TestLexerRequiredLanguages(t *testing.T) {
	tags := []string{
		"python", "py",
		"go", "golang",
		"rust", "rs",
		"cpp", "c++", "cc", "hpp",
		"c", "h",
		"javascript", "js",
		"typescript", "ts",
		"bash", "sh", "zsh", "shell",
	}
	for _, tag := range tags {
		if Lexer(tag) == nil {
			t.Errorf("no lexer for %q", tag)
		}
	}
	if Lexer("") != nil {
		t.Error("empty tag should not highlight")
	}
}

func TestSplit(t *testing.T) {
	segs := Split("Intro\n```go\nfunc main() {}\n```\nOutro")
	want := []Segment{
		{Text: "Intro"},
		{Code: true, Lang: "go", Text: "func main() {}"},
		{Text: "Outro"},
	}
	if len(segs) != len(want) {
		t.Fatalf("got %d segments, want %d: %+v", len(segs), len(want), segs)
	}
	for i := range want {
		if segs[i] != want[i] {
			t.Errorf("segment %d = %+v, want %+v", i, segs[i], want[i])
		}
	}
}
