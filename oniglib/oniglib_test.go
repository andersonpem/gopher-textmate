package oniglib

import (
	"strings"
	"testing"
)

func TestScannerEarliestMatch(t *testing.T) {
	s := NewScanner([]string{`bar`, `foo`})
	text := []rune("xx foo bar")
	res, err := s.FindNextMatch(text, 0, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if res == nil {
		t.Fatal("expected a match")
	}
	// "foo" starts earlier than "bar", so pattern index 1 should win.
	if res.PatternIndex != 1 {
		t.Errorf("expected pattern 1 (foo) to win, got %d", res.PatternIndex)
	}
	if res.Groups[0].Start != 3 {
		t.Errorf("expected match start 3, got %d", res.Groups[0].Start)
	}
}

func TestScannerTieBreaksByOrder(t *testing.T) {
	s := NewScanner([]string{`a`, `a`})
	res, _ := s.FindNextMatch([]rune("a"), 0, true, true)
	if res == nil || res.PatternIndex != 0 {
		t.Errorf("expected lowest pattern index to win on tie, got %+v", res)
	}
}

func TestAnchorAControlledByAllowA(t *testing.T) {
	r := NewRegex(`\Afoo`)
	// allowA true: \A behaves normally and matches at position 0.
	if caps, _ := r.match([]rune("foo"), 0, true, true); caps == nil {
		t.Error("expected \\A to match when allowA=true")
	}
	// allowA false: \A is neutralised and never matches.
	if caps, _ := r.match([]rune("foo"), 0, false, true); caps != nil {
		t.Error("expected \\A to be neutralised when allowA=false")
	}
}

func TestAnchorGControlledByAllowG(t *testing.T) {
	r := NewRegex(`\Gfoo`)
	if caps, _ := r.match([]rune("foo"), 0, true, true); caps == nil {
		t.Error("expected \\G to match when allowG=true")
	}
	if caps, _ := r.match([]rune("foo"), 0, true, false); caps != nil {
		t.Error("expected \\G to be neutralised when allowG=false")
	}
}

func TestPossessiveQuantifierNormalised(t *testing.T) {
	r := NewRegex(`(?:a)++b`)
	r.Warmup()
	caps, _ := r.match([]rune("aaab"), 0, true, true)
	if caps == nil {
		t.Errorf("expected possessive quantifier to be normalised and match; broken=%v", r.Broken())
	}
}

func TestBackRefSubstitution(t *testing.T) {
	got := SubstituteBackRefs(`^\1;`, []string{"FULL", "EOT"})
	if got != `^EOT;` {
		t.Errorf("expected ^EOT;, got %q", got)
	}
	// Metacharacters in the captured text must be escaped.
	got = SubstituteBackRefs(`\1`, []string{"", "a.b"})
	if got != `a\.b` {
		t.Errorf("expected a\\.b, got %q", got)
	}
}

func TestHasBackRefs(t *testing.T) {
	if !HasBackRefs(`^\1`) {
		t.Error("expected back-reference detection")
	}
	if HasBackRefs(`\\1`) {
		t.Error("escaped backslash before digit is not a back-reference")
	}
	if HasBackRefs(`\w+`) {
		t.Error("\\w is not a back-reference")
	}
}

func TestNormalizeOniguruma(t *testing.T) {
	cases := []struct{ in, want string }{
		// Possessive single-char quantifiers become atomic groups.
		{`a++`, `(?>a+)`},
		{`a*+`, `(?>a*)`},
		{`a?+`, `(?>a?)`},
		{`\.++`, `(?>\.+)`},
		{`(?:a)++`, `(?>(?:a)+)`},
		// Reluctant quantifiers are left for regexp2 to handle natively.
		{`a*?`, `a*?`},
		{`a+?b`, `a+?b`},
		// Possessive wrapping must respect nested classes and comments.
		{`([)])++`, `(?>([)])+)`},
		{`(a(?#comment [ comment))++`, `(?>(a(?#comment [ comment))+)`},
		// Interval validation.
		{`a{abc}+`, `a{abc}+`},     // not a valid interval: left untouched
		{`a{3,2}`, `(?>a{2,3})`},   // reversed range is possessive of {2,3}
		{`a{3}+`, `(?:a{3})+`},     // {n}+ is not possessive in default syntax
		{`a{2,3}+`, `(?:a{2,3})+`}, // {n,m}+ is not possessive either
		{`a{2,}+`, `(?:a{2,})+`},   // {n,}+ is not possessive either
		{`a{,3}`, `a{0,3}`},        // {,n} rewritten to {0,n} for regexp2
		{`a{,3}+`, `(?:a{0,3})+`},  // combined with the non-possessive '+'
		{`a{2,3}`, `a{2,3}`},       // normal interval untouched
		{`a{3}`, `a{3}`},           // fixed interval untouched
		// Quantifier characters inside a class are literal, not quantifiers.
		{`[a+]+`, `[a+]+`},
		{`[a*]++`, `(?>[a*]+)`},
		// Possessive quantifiers inside groups are normalized too.
		{`(a++)b`, `((?>a+))b`},
		{`(?=(x|y)++z)x`, `(?=(?>(x|y)+)z)x`},
		{`(a{3,2})b`, `((?>a{2,3}))b`},
		{`(?:a{2}+)b`, `(?:(?:a{2})+)b`},
		{`(?:a{,2})b`, `(?:a{0,2})b`},
		// Nested groups keep their output offsets valid despite wrapping.
		{`((a++)b++)++`, `(?>(((?>a+))(?>b+))+)`},
		// Group prefixes are preserved.
		{`(?<=a)`, `(?<=a)`},
		{`(?<n>a++)`, `(?<n>(?>a+))`},
		{`(?i)`, `(?i)`},
		{`(?i:a++)`, `(?i:(?>a+))`},
		{`\(a++\)`, `\((?>a+)\)`},
		{`([()a]+)++`, `(?>([()a]+)+)`},
		{`((?#x)a++)`, `((?#x)(?>a+))`},
		// Unbalanced parentheses are passed through without panicking.
		{`(`, `(`},
		{`)`, `)`},
		{`((a++)`, `(((?>a+))`},
		{`a)b`, `a)b`},
		{`(a(b)c)`, `(a(b)c)`},
		{`)^(`, `)^(`},
		{`(a))`, `(a))`},
		{`[a\`, `[a\`},
		{`(?#a\`, `(?#a\`},
		// Nested classes become unions; flat classes stay unchanged.
		{`[a[)]]`, `(?:[a]|[)])`},
		{`[a[b]c]`, `(?:[a]|[b]|[c])`},
		{`[a[^b]]`, `(?:[a]|[^b])`},
		{`[^a[b]]`, `(?:(?![a]|[b])[\s\S])`},
		{`[a[^b[^c]]]`, `(?:[a]|(?:(?![b]|[^c])[\s\S]))`},
		{`[[b]^]`, `(?:[b]|[\^])`},
		{`[]a[b]]`, `(?:[\]a]|[b])`},
		{`[a[]b]]`, `(?:[a]|[]b])`},
		{`[a[^]b]]`, `(?:[a]|[^]b])`},
		{`[a-[b]]`, `(?:[a-]|[b])`},
		{`[[a]-b]`, `(?:[a]|[-b])`},
		{`[[a-z0-9_\x{7f}-\x{10ffff},. \t?!-][^\x{00}-\x{7f}]]*`, `(?:[a-z0-9_\x{7f}-\x{10ffff},. \t?!-]|[^\x{00}-\x{7f}])*`},
		// POSIX brackets become union members; && stays verbatim.
		{`[[:alpha:]_]`, `(?:[\p{L}\p{Nl}\p{Other_Alphabetic}]|[_])`},
		{`[[:alpha:]]`, `(?:[\p{L}\p{Nl}\p{Other_Alphabetic}])`},
		{`[^[:space:]_]`, `(?:(?![\p{Z}\t-\r\x85]|[_])[\s\S])`},
		{`[[:^digit:]]`, `(?:[^\p{Nd}])`},
		{`[[:alpha:][:digit:]_-]+`, `(?:[\p{L}\p{Nl}\p{Other_Alphabetic}]|[\p{Nd}]|[_-])+`},
		{`[[:alpha:]]++`, `(?>(?:[\p{L}\p{Nl}\p{Other_Alphabetic}])+)`},
		{`[:alpha:]`, `[:alpha:]`},
		// Unclosed nested classes keep the flat reading; && stays verbatim.
		{`[[]`, `[[]`},
		{`[^[]`, `[^[]`},
		{`[a[b]`, `[a[b]`},
		{`[[:]a]x[d:]`, `(?:[:]|[a])x[d:]`},
		{`[a&&b]++`, `(?>[a&&b]+)`},
		{`[a-z&&[^b]]++`, `(?>[a-z&&[^b]]+)`},
		// Extended mode drops # comments and keeps the newline.
		{"(?x)a#c\nb", "(?x)a\nb"},
		{`(?x)\#a`, `(?x)\#a`},
		{`(?x)[#]a`, `(?x)[#]a`},
		{`a#b`, `a#b`},
		{"(?x)a ++", "(?x)(?>a +)"},
		{"(?x)(a) # c\n++", "(?x)(?>(a) \n+)"},
		{"(?x) (a#comment ] \n)++", "(?x) (?>(a\n)+)"},
		{"(?x)(a#c [ \n)++", "(?x)(?>(a\n)+)"},
		{"(?xi)a#c\nb", "(?xi)a\nb"},
		{"(?x)a(?-x)b#c", "(?x)a(?-x)b#c"},
		{"(?x)(?i-x)a#c\nb", "(?x)(?i-x)a#c\nb"},
		{"(?x:a#c\nb)c#d", "(?x:a\nb)c#d"},
		{"(?x)(?-x:a#b)c#d", "(?x)(?-x:a#b)c"},
		{"((?x)a#c\n)b#d", "((?x)a\n)b#d"},
	}
	for _, c := range cases {
		if got := normalizeOniguruma(c.in); got != c.want {
			t.Errorf("normalizeOniguruma(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	for _, in := range []string{
		strings.Repeat("[", 200000),
		strings.Repeat("[", 100000) + strings.Repeat("]", 100000),
		strings.Repeat("[]", 100000),
		strings.Repeat("[", 50000) + "a" + strings.Repeat("]", 50000),
		"(?x)" + strings.Repeat(" ", 200000),
		strings.Repeat("[[:a", 50000),
		strings.Repeat("[[:alpha:]]", 40000),
		"[" + strings.Repeat("[:alpha:]", 40000) + "]",
		strings.Repeat("[a[b]]", 40000),
	} {
		if normalizeOniguruma(in) == "" {
			t.Errorf("normalizeOniguruma(%d runes) returned empty string", len(in))
		}
	}
}

func TestLeadingBracketIsLiteral(t *testing.T) {
	cases := []struct {
		pattern, text string
		wantMatch     bool
	}{
		{`[]]`, `]`, true}, // []] == [\]]
		{`[]]`, `a`, false},
		{`[^]]`, `a`, true}, // [^]] negates a class containing ']'
		{`[^]]`, `]`, false},
		{`[]abc]`, `b`, true}, // leading ']' plus a,b,c
		{`[]abc]`, `x`, false},
	}
	for _, c := range cases {
		r := NewRegex(c.pattern)
		r.Warmup()
		if r.Broken() {
			t.Errorf("pattern %q failed to compile", c.pattern)
			continue
		}
		caps, _ := r.match([]rune(c.text), 0, true, true)
		if (caps != nil) != c.wantMatch {
			t.Errorf("%q against %q: match=%v, want %v", c.pattern, c.text, caps != nil, c.wantMatch)
		}
	}
}

func TestPossessiveWithNestedConstructsCompiles(t *testing.T) {
	for _, p := range []string{`([)])++`, `(a(?#comment [ comment))++`} {
		r := NewRegex(p)
		r.Warmup()
		if r.Broken() {
			t.Errorf("pattern %q should compile after normalization", p)
		}
	}
}

func TestUnknownPosixBracketRejected(t *testing.T) {
	for _, p := range []string{`[[:foo:]]`, `[[:Alpha:]]`} {
		r := NewRegex(p)
		r.Warmup()
		if !r.Broken() {
			t.Errorf("pattern %q should fail to compile like Oniguruma", p)
		}
		for _, text := range []string{"a", "f"} {
			if caps, _ := r.match([]rune(text), 0, true, true); caps != nil {
				t.Errorf("rejected pattern %q matched %q", p, text)
			}
		}
	}
}

func TestReversedIntervalMatches(t *testing.T) {
	// a{3,2} is the possessive form of a{2,3}: it matches 2 or 3 a's.
	r := NewRegex(`a{3,2}`)
	r.Warmup()
	if r.Broken() {
		t.Fatalf("a{3,2} should compile, got broken")
	}
	caps, _ := r.match([]rune("aaaa"), 0, true, true)
	if caps == nil {
		t.Fatal("expected a match")
	}
	if got := caps[0].End - caps[0].Start; got != 3 {
		t.Errorf("expected to match 3 a's (max of range), matched %d", got)
	}
}

func TestNeutralizeAnchorClassAware(t *testing.T) {
	cases := []struct {
		in      string
		letter  rune
		allowed bool
		want    string
	}{
		{`\Afoo`, 'A', false, `(?!)foo`},
		{`[\A]`, 'A', false, `[\x{FFFF}]`},
		{`\G[\G]`, 'G', false, `(?!)[\x{FFFF}]`},
		{`[]\Ab]`, 'A', false, `[]\x{FFFF}b]`},
		{`[^]\A]`, 'A', false, `[^]\x{FFFF}]`},
		{`[]\Gb]`, 'G', false, `[]\x{FFFF}b]`},
		{`\Afoo`, 'A', true, `\Afoo`},
		{`[\A]`, 'A', true, `[A]`},
		{`[\G]`, 'G', true, `[G]`},
		{`[]\Ab]`, 'A', true, `[]Ab]`},
		{`[a[\Ab]]`, 'A', true, `[a[Ab]]`},
	}
	for _, c := range cases {
		if got := neutralizeAnchor(c.in, c.letter, c.allowed); got != c.want {
			t.Errorf("neutralizeAnchor(%q, %q, %v) = %q, want %q", c.in, c.letter, c.allowed, got, c.want)
		}
	}
	r := NewRegex(`[]\Ab]`)
	for _, text := range []string{"!", "("} {
		if caps, _ := r.match([]rune(text), 0, false, false); caps != nil {
			t.Errorf("neutralized \\A matched %q", text)
		}
	}
	nested := NewRegex(`[a[\A]]`)
	if caps, _ := nested.match([]rune("a"), 0, false, false); caps == nil || caps[0].Start != 0 || caps[0].End != 1 {
		t.Errorf("neutralized [a[\\A]] should match \"a\", got %+v", caps)
	}
	if nested.Broken() {
		t.Fatal("nested class with neutralized anchor failed to compile")
	}
	for _, p := range []string{`[\Ab]`, `[\Gb]`, `[]\Ab]`, `[a[\Ab]]`} {
		cr := NewRegex(p)
		cr.Warmup()
		if cr.Broken() {
			t.Errorf("pattern %q should compile after Warmup", p)
			continue
		}
		for _, allow := range []bool{true, false} {
			if caps, _ := cr.match([]rune("b"), 0, allow, allow); caps == nil {
				t.Errorf("%q with allowed=%v should match \"b\"", p, allow)
			}
		}
	}
	src := normalizeOniguruma(`[[:alpha:]\A]`)
	if got := neutralizeAnchor(src, 'A', true); got != `(?:[\p{L}\p{Nl}\p{Other_Alphabetic}]|[A])` {
		t.Errorf("allowed anchor inside POSIX class = %q", got)
	}
	if got := neutralizeAnchor(src, 'A', false); got != `(?:[\p{L}\p{Nl}\p{Other_Alphabetic}]|[\x{FFFF}])` {
		t.Errorf("disallowed anchor inside POSIX class = %q", got)
	}
	anchor := NewRegex(`[[:alpha:]\A]`)
	anchor.Warmup()
	if anchor.Broken() {
		t.Fatal("POSIX class with anchor failed to compile after Warmup")
	}
	for _, allow := range []bool{true, false} {
		if caps, _ := anchor.match([]rune("a"), 0, allow, allow); caps == nil {
			t.Errorf("allowed=%v: POSIX class with anchor should match \"a\"", allow)
		}
		if caps, _ := anchor.match([]rune("!"), 0, allow, allow); caps != nil {
			t.Errorf("allowed=%v: POSIX class with anchor should not match \"!\"", allow)
		}
	}
}

func TestMultiDigitBackRefs(t *testing.T) {
	captured := make([]string, 13)
	captured[0] = "WHOLE"
	captured[1] = "one"
	captured[12] = "twelve"
	cases := []struct{ in, want string }{
		{`\0`, `WHOLE`},
		{`\1`, `one`},
		{`\12`, `twelve`}, // two-digit group
		{`\00001`, `one`}, // leading zeros
		{`\999`, ``},      // out of range: dropped
		{`\\1`, `\\1`},    // literal backslash then 1: not a back-reference
		{`\\\1`, `\\one`}, // literal backslash then back-reference
	}
	for _, c := range cases {
		if got := SubstituteBackRefs(c.in, captured); got != c.want {
			t.Errorf("SubstituteBackRefs(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNestedClassesAndExtendedCommentsMatch(t *testing.T) {
	cases := []struct {
		pattern, text string
		want          bool
	}{
		{`[a[)]]`, `a`, true},
		{`[a[)]]`, `)`, true},
		{`[a[)]]`, `]`, false},
		{`[a[b]c]`, `a`, true},
		{`[a[b]c]`, `b`, true},
		{`[a[b]c]`, `c`, true},
		{`[a[b]c]`, `d`, false},
		{`[a[^b]]`, `a`, true},
		{`[a[^b]]`, `b`, false},
		{`[a[^b]]`, `c`, true},
		{`[^a[b]]`, `a`, false},
		{`[^a[b]]`, `b`, false},
		{`[^a[b]]`, `c`, true},
		{"[^a[b]]", "\n", true},
		{`[a[^b[^c]]]`, `a`, true},
		{`[a[^b[^c]]]`, `b`, false},
		{`[a[^b[^c]]]`, `c`, true},
		{`[a[^b[^c]]]`, `d`, false},
		{`[[b]^]`, `b`, true},
		{`[[b]^]`, `^`, true},
		{`[[b]^]`, `]`, false},
		{`[a-[b]]`, `a`, true},
		{`[a-[b]]`, `-`, true},
		{`[a-[b]]`, `b`, true},
		{`[]a[b]]`, `]`, true},
		{`[]a[b]]`, `a`, true},
		{`[]a[b]]`, `b`, true},
		{`[]a[b]]`, `c`, false},
		{`[a[]b]]`, `]`, true},
		{`[a[]b]]`, `b`, true},
		{`[a[]b]]`, `a`, true},
		{`[a[]b]]`, `c`, false},
		{`[a[^]b]]`, `a`, true},
		{`[a[^]b]]`, `c`, true},
		{`[a[^]b]]`, `]`, false},
		{`[a[^]b]]`, `b`, false},
		{`[[a]-b]`, `-`, true},
		{`[[a]-b]`, `b`, true},
		{`[[a]-b]`, `a`, true},
		{`[[a]-b]`, `c`, false},
		{`[[]`, `[`, true},
		{`[[]`, `]`, false},
		{`[^[]`, `[`, false},
		{`[^[]`, `a`, true},
		{`[[:]a]x[d:]`, `:x:`, true},
		{`[[:]a]x[d:]`, `axd`, true},
		{`[[:]a]x[d:]`, `bx:`, false},
		{`([a[)]])++`, `))`, true},
		{`([a[)]])++`, `]`, false},
		{`[a[b]]+`, `ab`, true},
		{`([)])++`, `))))`, true},
		{`(a(?#comment [ comment))++`, `aaa`, true},
		{"(?x) (a#comment ] \n)++", `aaa`, true},
		{"(?x)a#c\nb", `ab`, true},
		{"(?x)a#c\nb", `ac`, false},
		{`(?x)\#`, `#`, true},
		{`(?x)\#`, `a`, false},
		{`(?x)[#]`, `#`, true},
		{`(?x)[#]`, `a`, false},
		{`a#b`, `a#b`, true},
		{"(?x)a ++", `aaa`, true},
		{"(?x)(a) # c\n++", `aaa`, true},
		{"(?x:a#c\nb)c#d", `abc#d`, true},
		{"(?x)(?-x:a#b)c#d", `a#bc`, true},
		{"(?x)(?-x:a#b)c#d", `a#bd`, false},
		{"((?x)a#c\n)b#d", `ab#d`, true},
		{"(?x)a(?-x)b#c", `ab#c`, true},
		{"(?x)(?i-x)a#c\nb", "a#c\nb", true},
		// POSIX bracket classes.
		{`[[:alnum:]]`, `a`, true},
		{`[[:alnum:]]`, `_`, false},
		{`[[:alpha:]]`, `a`, true},
		{`[[:alpha:]]`, `1`, false},
		{`[[:ascii:]]`, `a`, true},
		{`[[:ascii:]]`, `é`, false},
		{`[[:blank:]]`, "\t", true},
		{`[[:blank:]]`, `a`, false},
		{`[[:cntrl:]]`, "\n", true},
		{`[[:cntrl:]]`, `a`, false},
		{`[[:digit:]]`, `5`, true},
		{`[[:digit:]]`, `a`, false},
		{`[[:graph:]]`, `a`, true},
		{`[[:graph:]]`, ` `, false},
		{`[[:lower:]]`, `a`, true},
		{`[[:lower:]]`, `A`, false},
		{`[[:print:]]`, `a`, true},
		{`[[:print:]]`, "\n", false},
		{`[[:punct:]]`, `!`, true},
		{`[[:punct:]]`, `a`, false},
		{`[[:space:]]`, ` `, true},
		{`[[:space:]]`, `a`, false},
		{`[[:upper:]]`, `A`, true},
		{`[[:upper:]]`, `a`, false},
		{`[[:word:]]`, `_`, true},
		{`[[:word:]]`, `-`, false},
		{`[[:xdigit:]]`, `f`, true},
		{`[[:xdigit:]]`, `g`, false},
		{`[^[:space:]_]`, `a`, true},
		{`[^[:space:]_]`, ` `, false},
		{`[^[:space:]_]`, `_`, false},
		{`[[:^digit:]]`, `a`, true},
		{`[[:^digit:]]`, `5`, false},
		{`[[:alpha:][:digit:]_-]+`, `a1_-`, true},
		{`[[:alpha:][:digit:]_-]+`, `!`, false},
		{`[[:alpha:]]++`, `abc`, true},
		{`[[:alpha:]]++`, `1`, false},
		{`[[:alpha:]]`, `é`, true},
		{`[[:upper:]]`, `É`, true},
		{`[[:alpha:]]`, "\u0301", false}, // combining accent
		{`[[:word:]]`, "\u0301", true},
		{`[[:alpha:]]`, "\u2167", true}, // roman numeral eight
		{`[[:upper:]]`, "\u2167", true},
		{`[[:lower:]]`, "\u2177", true},
		{`[[:cntrl:]]`, "\u00ad", false}, // soft hyphen, a format character
		{`[[:punct:]]`, `$`, false},
		{`[[:foo]]`, `o`, true}, // no ":]", so an ordinary nested class
		// POSIX traps: outside a class, inside &&, unknown names.
		{`[:alpha:]`, `a`, true},
		{`[:alpha:]`, `o`, false},
		{`[[:alpha:]&&[a]]`, `b`, false},
	}
	for _, c := range cases {
		r := NewRegex(c.pattern)
		r.Warmup()
		if r.Broken() {
			t.Errorf("pattern %q failed to compile", c.pattern)
			continue
		}
		caps, _ := r.match([]rune(c.text), 0, true, true)
		if (caps != nil) != c.want {
			t.Errorf("%q against %q: match=%v, want %v", c.pattern, c.text, caps != nil, c.want)
		}
	}
}

func TestUnicodeCodepointEscapes(t *testing.T) {
	// \x{...} with codepoints beyond U+FFFF must compile and match.
	r := NewRegex(`[\x{7f}-\x{10ffff}]+`)
	caps, _ := r.match([]rune("héllo☃"), 0, true, true)
	if caps == nil {
		t.Errorf("expected unicode class to match; broken=%v", r.Broken())
	}
}
