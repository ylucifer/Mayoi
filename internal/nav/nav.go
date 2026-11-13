// Package nav indexes the definitions of a workspace's code files, so a
// Ctrl+Click on a word can jump to where it is declared. Parsing is best
// effort: tree-sitter grammars give the definitions of the languages whose
// grammar the app embeds, and a word may match several declarations, in
// which case the caller picks.
package nav

import (
	"bytes"
	"sync"
	"unicode/utf8"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

// languages lists the languages the app embeds a grammar blob for, with
// the file name extensions each claims. Keep this set in step with the
// grammar_subset_<lang> build tags the release build passes (see
// AGENTS.md): a language here without its blob fails to load, and a blob
// without a language here is dead weight.
var languages = map[string][]string{
	"go":         {".go"},
	"javascript": {".js", ".jsx", ".mjs", ".cjs"},
	"typescript": {".ts", ".mts", ".cts"},
	"tsx":        {".tsx"},
	"python":     {".py", ".pyi"},
	"rust":       {".rs"},
	"c":          {".c", ".h"},
	"cpp":        {".cpp", ".cc", ".cxx", ".hpp", ".hh", ".hxx"},
	"d":          {".d"},
	"java":       {".java"},
	"c_sharp":    {".cs"},
	"kotlin":     {".kt", ".kts"},
	"ruby":       {".rb"},
	"php":        {".php"},
	"swift":      {".swift"},
	"dart":       {".dart"},
	"scala":      {".scala", ".sc"},
	"bash":       {".sh", ".bash", ".zsh"},
	"lua":        {".lua"},
	"zig":        {".zig"},
	"powershell": {".ps1", ".psm1"},
	"sql":        {".sql"},
	"elixir":     {".ex", ".exs"},
}

// extLang maps a lower-cased extension to its language name.
var extLang = func() map[string]string {
	m := make(map[string]string, 32)
	for lang, exts := range languages {
		for _, ext := range exts {
			m[ext] = lang
		}
	}
	return m
}()

// LangOf names the nav language of a file name, or "" when the file is
// one nav does not parse.
func LangOf(fileName string) string {
	for i := len(fileName) - 1; i >= 0; i-- {
		if fileName[i] == '.' {
			return extLang[fileName[i:]]
		}
		if fileName[i] == '/' || fileName[i] == '\\' {
			break
		}
	}
	return ""
}

// def is one definition a grammar's tags query found: the word declared,
// where it sits, and what it is.
type def struct {
	name string
	line int    // 0-based row
	col  int    // runes from the line start to the name
	kind string // "function", "class", …
}

// taggers holds one Tagger per language, built on first use: compiling a
// tags query and loading a grammar blob cost tens of milliseconds, and a
// workspace mixes many languages over its life.
type taggers struct {
	mu sync.Mutex
	m  map[string]*gts.Tagger
}

// for returns the Tagger of a language, or nil when the language is
// unknown to the grammar registry or has no tags query.
func (t *taggers) forLang(lang string) *gts.Tagger {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.m == nil {
		t.m = make(map[string]*gts.Tagger, len(languages))
	}
	if tg, ok := t.m[lang]; ok {
		return tg
	}
	var tg *gts.Tagger
	if entry := grammars.DetectLanguage("x." + extOf(lang)); entry == nil {
		navLogf("tagger detect nil lang=%s", lang)
	} else {
		q := grammars.ResolveTagsQuery(*entry) + queryExtras[lang]
		if t2, err := gts.NewTagger(entry.Language(), q); err == nil {
			tg = t2
		} else {
			navLogf("tagger err lang=%s len=%d err=%v", lang, len(q), err)
			if q = grammars.ResolveTagsQuery(*entry); q != "" {
				// An extra whose grammar moved names compiles out: keep
				// the definitions the inferred query still finds.
				if t2, err := gts.NewTagger(entry.Language(), q); err == nil {
					tg = t2
				} else {
					navLogf("tagger inferred err lang=%s len=%d err=%v", lang, len(q), err)
				}
			}
		}
	}
	navLogf("tagger lang=%s ok=%v", lang, tg != nil)
	t.m[lang] = tg
	return tg
}

// extOf takes any extension of a language, enough for DetectLanguage to
// resolve it.
func extOf(lang string) string {
	return languages[lang][0][1:] // ".go" → "go"
}

// queryExtras adds the definitions the inferred tags queries leave out:
// variables, constants and fields, whose shapes differ per language.
// Each pattern is verified against its grammar; a pattern whose node
// names an upgrade renames fails to compile, and the language then falls
// back on the inferred query alone.
var queryExtras = map[string]string{
	"go": `
(var_declaration (var_spec name: (identifier) @name)) @definition.variable
(const_declaration (const_spec name: (identifier) @name)) @definition.constant
(field_declaration name: (field_identifier) @name) @definition.field
(short_var_declaration left: (expression_list (identifier) @name)) @definition.variable
`,
	"javascript": `
(variable_declarator name: (identifier) @name) @definition.variable
`,
	"typescript": `
(variable_declarator name: (identifier) @name) @definition.variable
(type_alias_declaration name: (type_identifier) @name) @definition.type
`,
	"python": `
(assignment left: (identifier) @name) @definition.variable
`,
	"rust": `
(const_item name: (identifier) @name) @definition.constant
(static_item name: (identifier) @name) @definition.constant
`,
}

// defsOf reads the definitions a Tagger finds in a source. Tags report
// byte columns within their row; the editor works in runes, so the name
// column is converted through the runes of the line before it.
func defsOf(tg *gts.Tagger, src []byte) []def {
	// starts[i] is where row i begins; the last entry is one past the
	// final row the file has, since a tag may sit on the last row.
	starts := make([]int, 1, 1+bytes.Count(src, []byte{'\n'}))
	for i, b := range src {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	var out []def
	for _, t := range tg.Tag(src) {
		if len(t.Kind) < 11 || t.Kind[:11] != "definition." {
			continue
		}
		row := int(t.NameRange.StartPoint.Row)
		if row >= len(starts) {
			continue
		}
		col := int(t.NameRange.StartPoint.Column)
		if e := starts[row] + col; e <= len(src) && utf8.Valid(src[starts[row]:e]) {
			col = utf8.RuneCount(src[starts[row]:e])
		}
		out = append(out, def{name: t.Name, line: row, col: col, kind: t.Kind[len("definition."):]})
	}
	return out
}
