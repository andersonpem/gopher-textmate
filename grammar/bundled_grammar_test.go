package grammar

import (
	"strings"
	"testing"

	"github.com/andersonpem/gopher-textmate/oniglib"
)

func TestBundledGrammarPatternsCompile(t *testing.T) {
	reg := NewRegistry()
	for _, path := range []string{"../grammars/php.tmLanguage.json", "../grammars/html.tmLanguage.json"} {
		if _, err := reg.LoadGrammarFile(path); err != nil {
			t.Fatal(err)
		}
	}
	for _, scope := range []string{"source.php", "text.html.php"} {
		if _, err := reg.Grammar(scope); err != nil {
			t.Fatalf("compile %s: %v", scope, err)
		}
	}
	reg.Warmup()

	var broken []string
	total := 0
	check := func(re *oniglib.Regex) {
		total++
		if re.Broken() {
			broken = append(broken, re.Source())
		}
	}
	for _, rule := range reg.rules {
		switch rt := rule.(type) {
		case *MatchRule:
			check(rt.match)
		case *BeginEndRule:
			check(rt.begin)
			if rt.endRegex != nil {
				check(rt.endRegex)
			}
		case *BeginWhileRule:
			check(rt.begin)
			if rt.whileRegex != nil {
				check(rt.whileRegex)
			}
		}
	}
	t.Logf("compiled %d patterns, %d broken", total, len(broken))
	// The one expected failure is \g<name>, which regexp2 does not support.
	if len(broken) != 1 || !strings.Contains(broken[0], `\g<name>`) {
		t.Fatalf("unexpected broken patterns: %q", broken)
	}
}

func TestPHPRexpHeredocComment(t *testing.T) {
	g := loadPHP(t)
	lines := []string{
		`<?php`,
		`$re = <<<REGEXP`,
		`# comment`,
		`REGEXP;`,
	}
	var state *StateStack
	for _, line := range lines {
		toks, next := g.TokenizeLine(line, state)
		state = next
		if line != `# comment` {
			continue
		}
		var found bool
		for _, tk := range toks {
			if hasScope(tk, "comment.line.number-sign.php") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected # comment in REGEXP heredoc to have scope comment.line.number-sign.php")
		}
	}
}

func TestPHPTypedPropertyAndRegexScopes(t *testing.T) {
	g := loadPHP(t)
	cases := []struct {
		line, text string
		scopes     []string
	}{
		{`private int $x;`, "private", []string{"storage.modifier.php"}},
		{`private int $x;`, "int", []string{"keyword.other.type.php"}},
		{`private int $x;`, "x", []string{"variable.other.php"}},
		{`public function __construct(private int $y) {}`, "int", []string{"meta.function.parameter.promoted-property.php", "keyword.other.type.php"}},
		{`public function __construct(private int $y) {}`, "y", []string{"meta.function.parameter.promoted-property.php", "variable.other.php"}},
		{`$a = "/ab+c/i";`, "+", []string{"string.regexp.double-quoted.php", "keyword.operator.regexp.php"}},
		{`$b = '/ab+c/i';`, "+", []string{"string.regexp.single-quoted.php", "keyword.operator.regexp.php"}},
	}
	for _, c := range cases {
		tk := findToken(t, g, c.line, c.text)
		if tk.Start < 0 {
			t.Errorf("%q: token %q not found", c.line, c.text)
			continue
		}
		for _, scope := range c.scopes {
			if !hasScope(tk, scope) {
				t.Errorf("%q token %q: expected scope %q, got %v", c.line, c.text, scope, tk.Scopes)
			}
		}
	}
}
