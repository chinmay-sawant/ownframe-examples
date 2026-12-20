package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

var idRe = regexp.MustCompile(`^[phfqlt]-\d{3}$`)

func TestArticleBasics(t *testing.T) {
	as := articles()
	want := []string{"coast", "kyoto", "bidi"}
	if len(as) != 3 {
		t.Fatalf("got %d articles", len(as))
	}
	for i, a := range as {
		if a.ID != want[i] {
			t.Errorf("article %d id %q want %q", i, a.ID, want[i])
		}
		if a.Title == "" || a.Deck == "" || a.Byline == "" || a.Kicker == "" || a.Lang == "" {
			t.Errorf("%s: missing masthead fields", a.ID)
		}
		seen := map[string]bool{}
		for j, b := range a.Blocks {
			if !idRe.MatchString(b.ID) {
				t.Errorf("%s: bad id %q", a.ID, b.ID)
			}
			if seen[b.ID] {
				t.Errorf("%s: duplicate id %s", a.ID, b.ID)
			}
			seen[b.ID] = true
			if !strings.Contains(b.HTML, `id="`+b.ID+`"`) {
				t.Errorf("%s: html lacks own id %s", a.ID, b.ID)
			}
			// running counter
			if want := j + 1; !strings.HasSuffix(b.ID, "-"+pad3(want)) {
				t.Errorf("%s: block %d has id %s, counter not running", a.ID, j, b.ID)
			}
			if b.Lines < 1 {
				t.Errorf("%s: %s Lines < 1", a.ID, b.ID)
			}
		}
	}
	if articleByID("nope").ID != "coast" || articleByID("kyoto").ID != "kyoto" {
		t.Error("articleByID lookup/fallback broken")
	}
}

func pad3(n int) string { return fmt.Sprintf("%03d", n) }

func TestCoastKinds(t *testing.T) {
	a := articleByID("coast")
	if a.Lang != "en" || a.Vertical || a.RTL {
		t.Error("coast flags wrong")
	}
	if a.Blocks[0].Kind != "p" {
		t.Error("first block must be a paragraph")
	}
	count := map[string]int{}
	var round, wide, words int
	for _, b := range a.Blocks {
		count[b.Kind]++
		if b.Kind == "figure" {
			if strings.Contains(b.HTML, `class="fig round"`) {
				round++
			}
			if strings.Contains(b.HTML, `class="fig wide"`) {
				wide++
			}
			if !strings.Contains(b.HTML, "<figcaption>") {
				t.Errorf("%s no caption", b.ID)
			}
		}
		if b.Kind == "p" {
			words += len(strings.Fields(b.HTML))
		}
	}
	checks := []struct {
		name string
		got  int
		min  int
	}{{"h2", count["h2"], 2}, {"figure", count["figure"], 3}, {"round", round, 1}, {"wide", wide, 1},
		{"quote", count["quote"], 2}, {"list", count["list"], 1}, {"olist", count["olist"], 1},
		{"table", count["table"], 1}, {"p", count["p"], 30}, {"words", words, 1800}}
	for _, c := range checks {
		if c.got < c.min {
			t.Errorf("%s: %d < %d", c.name, c.got, c.min)
		}
	}
	for _, b := range a.Blocks {
		switch b.Kind {
		case "olist":
			if !strings.Contains(b.HTML, `<ol class="counted"`) {
				t.Error("olist markup")
			}
		case "table":
			if !strings.Contains(b.HTML, "<thead>") || strings.Count(b.HTML, "<tr>") < 7 {
				t.Error("table needs thead and 6 rows")
			}
		case "quote":
			if !strings.Contains(b.HTML, `<blockquote class="pull"`) || !strings.Contains(b.HTML, "<cite>") {
				t.Error("quote markup")
			}
		}
	}
}

func TestKyoto(t *testing.T) {
	a := articleByID("kyoto")
	if !a.Vertical || a.Lang != "ja" {
		t.Fatal("kyoto must be vertical ja")
	}
	var hira, kanji, digit, latin bool
	for _, b := range a.Blocks {
		if b.Kind == "table" || b.Kind == "list" || b.Kind == "olist" {
			t.Errorf("unexpected kind %s", b.Kind)
		}
		for _, r := range b.HTML {
			switch {
			case unicode.Is(unicode.Hiragana, r):
				hira = true
			case unicode.Is(unicode.Han, r):
				kanji = true
			case r >= '0' && r <= '9':
				digit = true
			case r >= 'A' && r <= 'z' && unicode.IsLetter(r):
				latin = true
			}
		}
	}
	if !hira || !kanji || !digit || !latin {
		t.Errorf("hira=%v kanji=%v digit=%v latin=%v", hira, kanji, digit, latin)
	}
}

func TestBidi(t *testing.T) {
	a := articleByID("bidi")
	if !a.RTL || a.Lang != "ar" {
		t.Fatal("bidi must be rtl ar")
	}
	var ar, he, bdi bool
	for _, b := range a.Blocks {
		for _, r := range b.HTML {
			ar = ar || unicode.Is(unicode.Arabic, r)
			he = he || unicode.Is(unicode.Hebrew, r)
		}
		bdi = bdi || strings.Contains(b.HTML, "<bdi")
	}
	if !ar || !he || !bdi {
		t.Errorf("arabic=%v hebrew=%v bdi=%v", ar, he, bdi)
	}
}

func TestArtCSS(t *testing.T) {
	css := artCSS()
	for _, c := range []string{"bay", "harbour", "boats", "market", "lantern", "temple"} {
		if !strings.Contains(css, ".art-"+c) {
			t.Errorf("missing .art-%s", c)
		}
	}
	if strings.Contains(css, "url(") || strings.Contains(css, "data:") {
		t.Error("art css must not reference images")
	}
}
