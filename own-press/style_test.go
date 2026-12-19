package main

import (
	"regexp"
	"strings"
	"testing"
)

var genericFamilies = map[string]bool{
	"georgia": true, "serif": true, "sans-serif": true, "monospace": true,
	"liberation sans": true, "liberation serif": true, "liberation mono": true,
}

func registeredFamilies() map[string]bool {
	m := map[string]bool{}
	re := regexp.MustCompile(`font-family:"([^"]+)"`)
	for _, s := range re.FindAllStringSubmatch(fontFaceCSS(), -1) {
		m[s[1]] = true
	}
	return m
}

func balanced(s string) bool {
	d := 0
	for _, r := range s {
		switch r {
		case '{':
			d++
		case '}':
			d--
			if d < 0 {
				return false
			}
		}
	}
	return d == 0
}

// familyNames extracts the family names of one font-family value, ignoring var().
func familyNames(v string) []string {
	v = strings.ReplaceAll(v, "var(--body-font,", "")
	v = strings.ReplaceAll(v, "var(--head-font,", "")
	v = strings.ReplaceAll(v, ")", "")
	var out []string
	for _, p := range strings.Split(v, ",") {
		p = strings.Trim(strings.TrimSpace(p), `"'`)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func TestEditionIDsAndFields(t *testing.T) {
	want := []string{"newspaper", "fashion", "travel", "science", "sports", "architecture", "retro", "tokyo", "bidi"}
	eds := editions()
	if len(eds) != len(want) {
		t.Fatalf("got %d editions", len(eds))
	}
	reg := registeredFamilies()
	for i, e := range eds {
		if e.ID != want[i] {
			t.Errorf("edition %d id %q want %q", i, e.ID, want[i])
		}
		if e.Cols <= 0 || e.CSS == "" || e.Name == "" || e.Article == "" || e.Tagline == "" {
			t.Errorf("%s: incomplete fields", e.ID)
		}
		if e.Vertical != (e.ID == "tokyo") {
			t.Errorf("%s: Vertical=%v", e.ID, e.Vertical)
		}
		if !reg[e.BodyFont] {
			t.Errorf("%s: BodyFont %q not registered", e.ID, e.BodyFont)
		}
		for _, f := range e.Fonts {
			if !reg[f] {
				t.Errorf("%s: Fonts entry %q not registered", e.ID, f)
			}
		}
		for _, c := range e.Swatch {
			if !regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(c) {
				t.Errorf("%s: bad swatch %q", e.ID, c)
			}
		}
		if len(e.CSS) > 9000 {
			t.Errorf("%s: CSS is %d bytes", e.ID, len(e.CSS))
		}
	}
}

func TestEditionScoping(t *testing.T) {
	selRe := regexp.MustCompile(`(?m)(?:^|\})\s*([^{}]+)\{`)
	for _, e := range editions() {
		own := ".ed-" + e.ID
		if !balanced(e.CSS) {
			t.Errorf("%s: unbalanced braces", e.ID)
		}
		for _, o := range editions() {
			if o.ID != e.ID && strings.Contains(e.CSS, ".ed-"+o.ID) {
				t.Errorf("%s: leaks .ed-%s", e.ID, o.ID)
			}
		}
		for _, m := range selRe.FindAllStringSubmatch(e.CSS, -1) {
			for _, sel := range strings.Split(m[1], ",") {
				if !strings.HasPrefix(strings.TrimSpace(sel), own) {
					t.Errorf("%s: selector %q not scoped", e.ID, strings.TrimSpace(sel))
				}
			}
		}
		for _, tok := range []string{"@H", "@B", "@M", "&"} {
			if strings.Contains(e.CSS, tok) {
				t.Errorf("%s: unexpanded token %s", e.ID, tok)
			}
		}
		if !strings.Contains(e.CSS, "column-count:var(--cols,") {
			t.Errorf("%s: no --cols column-count", e.ID)
		}
	}
}

func TestEditionFontFamiliesRegistered(t *testing.T) {
	reg := registeredFamilies()
	re := regexp.MustCompile(`font-family:([^;}]+)`)
	for _, e := range editions() {
		for _, m := range re.FindAllStringSubmatch(e.CSS, -1) {
			for _, n := range familyNames(m[1]) {
				if !reg[n] && !genericFamilies[strings.ToLower(n)] {
					t.Errorf("%s: family %q unresolved in %q", e.ID, n, m[1])
				}
			}
		}
	}
}

func TestThemes(t *testing.T) {
	want := []string{"light", "dark", "sepia", "paper"}
	th := themes()
	if len(th) != 4 {
		t.Fatalf("got %d themes", len(th))
	}
	for i, x := range th {
		if x.ID != want[i] {
			t.Errorf("theme %d id %q want %q", i, x.ID, want[i])
		}
		if !balanced(x.CSS) || x.CSS == "" {
			t.Errorf("%s: bad css", x.ID)
		}
		for _, v := range []string{"--ink:", "--paper:", "--accent:", "--muted:", "--rule:", "--card:"} {
			if !strings.Contains(x.CSS, v) {
				t.Errorf("%s: missing %s", x.ID, v)
			}
		}
		for _, o := range th {
			if o.ID != x.ID && strings.Contains(x.CSS, ".th-"+o.ID) {
				t.Errorf("%s leaks .th-%s", x.ID, o.ID)
			}
		}
		if !strings.Contains(x.CSS, ".th-"+x.ID) || themeByID(x.ID).ID != x.ID {
			t.Errorf("%s: scoping/lookup", x.ID)
		}
	}
	if themeByID("nope").ID != "light" {
		t.Error("themeByID fallback should be light")
	}
}

func TestFontFaceCSS(t *testing.T) {
	css := fontFaceCSS()
	if !balanced(css) {
		t.Error("unbalanced")
	}
	if strings.Contains(css, "url(data:") {
		t.Error("data: url")
	}
	urls := regexp.MustCompile(`url\("([^"]+)"\)`).FindAllStringSubmatch(css, -1)
	if len(urls) < 14 {
		t.Errorf("only %d faces", len(urls))
	}
	for _, u := range urls {
		l := strings.ToLower(u[1])
		if !strings.HasPrefix(l, "https://") || !strings.HasSuffix(l, ".ttf") {
			t.Errorf("bad url %s", u[1])
		}
		for _, bad := range []string{".woff2", ".otf", ".eot"} {
			if strings.Contains(l, bad) {
				t.Errorf("%s contains %s", u[1], bad)
			}
		}
	}
	if strings.Count(css, "@font-face") != len(urls) {
		t.Error("face/url count mismatch")
	}
}

func TestFontFamiliesRegistered(t *testing.T) {
	reg := registeredFamilies()
	kinds := map[string]bool{"serif": true, "sans": true, "display": true, "mono": true, "jp": true, "arabic": true}
	fams := fontFamilies()
	if len(fams) == 0 {
		t.Fatal("no families")
	}
	for _, f := range fams {
		if f.Name == "" || !kinds[f.Kind] {
			t.Errorf("bad entry %+v", f)
		}
		names := familyNames(f.Stack)
		if len(names) < 2 {
			t.Errorf("%s: stack lacks fallback", f.Name)
		}
		for _, n := range names {
			if !reg[n] && !genericFamilies[strings.ToLower(n)] {
				t.Errorf("%s: %q not registered", f.Name, n)
			}
		}
		last := strings.ToLower(names[len(names)-1])
		if last != "serif" && last != "sans-serif" && last != "monospace" {
			t.Errorf("%s: stack must end in a generic", f.Name)
		}
	}
}
