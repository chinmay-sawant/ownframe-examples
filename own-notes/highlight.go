//go:build !js

//nolint:mnd // the numbers are the lengths of the tokens matched beside them
package main

import (
	"path/filepath"
	"strings"
)

// language is how one file type is coloured and commented.
type language struct {
	name, comment string
	block         bool // has /* */ comments
	quotes        string
	keywords      map[string]bool
}

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

const jsWords = "async await break case catch class const continue default delete else export extends false finally for from function if import in instanceof let new null of return static super switch this throw true try typeof undefined var while yield"

// lexer is what carries over from one line to the next.
type lexer struct {
	comment string // the closer of an open comment
	embed   string // "style" or "script" inside an HTML file
	depth   int    // CSS brace depth
	tag     bool   // inside an HTML tag
}

func languageFor(name string) language {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".go":
		return language{"Go", "//", true, "\"'`", words("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var nil true false string int bool error")}
	case ".js", ".jsx", ".mjs":
		return language{"JavaScript", "//", true, "\"'`", words(jsWords)}
	case ".ts", ".tsx":
		return language{"TypeScript", "//", true, "\"'`", words(jsWords + " abstract any as boolean declare enum implements interface keyof namespace never number private protected public readonly string type unknown void")}
	case ".html", ".htm":
		return language{name: "HTML"}
	case ".xml", ".svg":
		return language{name: "XML"}
	case ".css", ".scss":
		return language{name: "CSS", block: true}
	case ".c", ".h", ".cpp", ".hpp", ".cc":
		return language{"C++", "//", true, "\"'", words("auto bool break case char class const continue default delete do double else enum extern false float for if include inline int long namespace new nullptr private public return short signed sizeof static struct switch template this true typedef unsigned using virtual void volatile while")}
	case ".java":
		return language{"Java", "//", true, "\"'", words("abstract boolean break byte case catch char class continue default do double else enum extends final finally float for if implements import instanceof int interface long new null package private protected public record return short static super switch this throw throws true false try var void while")}
	case ".rs":
		return language{"Rust", "//", true, "\"", words("as async await break const continue crate else enum extern false fn for if impl in let loop match mod move mut pub ref return self Self static struct super trait true type unsafe use where while i32 i64 u32 u64 usize bool str String Vec Option Result")}
	case ".py":
		return language{"Python", "#", false, "\"'", words("and as assert async await break class continue def del elif else except False finally for from global if import in is lambda None not or pass raise return True try while with yield")}
	case ".sql":
		return language{"SQL", "--", true, "'", words("select from where insert into values update set delete create table primary key not null join left on group by order having limit as and or SELECT FROM WHERE INSERT INTO VALUES UPDATE SET DELETE CREATE TABLE PRIMARY KEY NOT NULL JOIN LEFT ON GROUP BY ORDER HAVING LIMIT AS AND OR INTEGER TEXT")}
	case ".json":
		return language{"JSON", "", false, "\"", words("true false null")}
	case ".md":
		return language{name: "Markdown"}
	case ".ini", ".toml", ".conf", ".yml", ".yaml":
		return language{"Config", "#", false, "\"'", words("true false on off")}
	case ".log":
		return language{name: "Log"}
	case ".sh":
		return language{"Shell", "#", false, "\"'", words("if then else fi for in do done case esac function return export local echo set")}
	}
	return language{name: "Normal text"}
}

// paint returns a class letter per rune and the state for the next line:
// c comment, s string, n number, k keyword, t tag, a attribute, r property,
// l selector, h heading, e error, w warning.
func (lang language) paint(line []rune, st lexer) ([]byte, lexer) {
	out := make([]byte, len(line))
	switch lang.name {
	case "HTML", "XML":
		return out, paintMarkup(line, out, st, lang.name == "HTML")
	case "CSS":
		return out, paintCSS(line, out, st)
	}
	open := st.comment != ""
	fill := func(from, to int, c byte) {
		for i := from; i < to; i++ {
			out[i] = c
		}
	}
	text := string(line)
	switch lang.name {
	case "Markdown":
		switch t := strings.TrimSpace(text); {
		case strings.HasPrefix(t, "#"):
			fill(0, len(line), 'h')
		case strings.HasPrefix(t, ">"):
			fill(0, len(line), 'c')
		default:
			for i := 0; i < len(line); i++ {
				if line[i] == '`' {
					j := i + 1
					for j < len(line) && line[j] != '`' {
						j++
					}
					fill(i, min(j+1, len(line)), 's')
					i = j
				} else if i == len(line)-len([]rune(strings.TrimLeft(text, " "))) && (line[i] == '-' || line[i] == '*') {
					out[i] = 'k'
				}
			}
		}
		return out, st
	case "Log":
		for word, c := range map[string]byte{"ERROR": 'e', "WARN": 'w', "INFO": 'k', "DEBUG": 'c'} {
			if i := strings.Index(text, word); i >= 0 {
				at := len([]rune(text[:i]))
				fill(at, at+len(word), c)
			}
		}
		return out, st
	case "Normal text":
		return out, st
	}
	has := func(i int, s string) bool {
		return s != "" && i+len(s) <= len(line) && string(line[i:i+len(s)]) == s
	}
	for i := 0; i < len(line); {
		r := line[i]
		switch {
		case open || (lang.block && has(i, "/*")):
			j := i
			if !open {
				j += 2
			}
			for j < len(line) && !has(j, "*/") {
				j++
			}
			open = j >= len(line)
			end := min(j+2, len(line))
			fill(i, end, 'c')
			i = end
		case has(i, lang.comment):
			fill(i, len(line), 'c')
			i = len(line)
		case strings.ContainsRune(lang.quotes, r):
			j := i + 1
			for j < len(line) && line[j] != r {
				if line[j] == '\\' {
					j++
				}
				j++
			}
			end := min(j+1, len(line))
			fill(i, end, 's')
			i = end
		case wordRune(r):
			j := i
			for j < len(line) && (wordRune(line[j]) || (line[j] == '.' && r >= '0' && r <= '9')) {
				j++
			}
			if r >= '0' && r <= '9' {
				fill(i, j, 'n')
			} else if lang.keywords[string(line[i:j])] {
				fill(i, j, 'k')
			}
			i = j
		default:
			i++
		}
	}
	st.comment = ""
	if open {
		st.comment = "*/"
	}
	return out, st
}

func starts(line []rune, i int, s string) bool {
	for _, r := range s {
		if i >= len(line) || line[i] != r {
			return false
		}
		i++
	}
	return true
}

// closeAt is the index after the first closer at or after i, or -1.
func closeAt(line []rune, i int, closer string) int {
	for ; i < len(line); i++ {
		if starts(line, i, closer) {
			return i + len(closer)
		}
	}
	return -1
}

func colour(out []byte, from, to int, c byte) {
	for i := from; i < to; i++ {
		out[i] = c
	}
}

func nameRune(r rune) bool { return wordRune(r) || r == '-' || r == ':' }

// quoted colours the string starting at i and returns the index after it.
func quoted(line []rune, out []byte, i int) int {
	j := i + 1
	for j < len(line) && line[j] != line[i] {
		j++
	}
	end := min(j+1, len(line))
	colour(out, i, end, 's')
	return end
}

// paintMarkup colours HTML and XML, handing style and script bodies on.
func paintMarkup(line []rune, out []byte, st lexer, embeds bool) lexer {
	lower := []rune(strings.ToLower(string(line)))
	if len(lower) != len(line) {
		lower = line
	}
	for i := 0; i < len(line); {
		switch {
		case st.embed != "":
			end := len(line)
			for j := i; j < len(line); j++ {
				if starts(lower, j, "</"+st.embed) {
					end = j
					break
				}
			}
			inner := lexer{comment: st.comment, depth: st.depth}
			var part []byte
			if st.embed == "style" {
				part = out[i:end]
				inner = paintCSS(line[i:end], part, inner)
			} else {
				part, inner = languageFor("x.js").paint(line[i:end], inner)
				copy(out[i:end], part)
			}
			st.comment, st.depth = inner.comment, inner.depth
			if end < len(line) {
				st.embed, st.comment, st.depth = "", "", 0
			}
			i = end
		case st.comment != "":
			end := closeAt(line, i, st.comment)
			if end < 0 {
				colour(out, i, len(line), 'c')
				return st
			}
			colour(out, i, end, 'c')
			i, st.comment = end, ""
		case starts(line, i, "<!--"):
			colour(out, i, i+4, 'c')
			i, st.comment = i+4, "-->"
		case st.tag:
			switch r := line[i]; {
			case r == '>':
				out[i], st.tag = 't', false
				i++
				for _, name := range []string{"style", "script"} {
					// The tag being closed here opened an embedded body.
					open := strings.LastIndex(string(lower[:i]), "<"+name)
					if embeds && open >= 0 && !strings.Contains(string(lower[open:i-1]), ">") {
						st.embed = name
					}
				}
			case r == '"' || r == '\'':
				i = quoted(line, out, i)
			case r == '/' || r == '?':
				out[i] = 't'
				i++
			case nameRune(r):
				out[i] = 'a'
				i++
			default:
				i++
			}
		case line[i] == '<':
			j := i + 1
			for j < len(line) && (line[j] == '/' || line[j] == '!' || line[j] == '?') {
				j++
			}
			for j < len(line) && nameRune(line[j]) {
				j++
			}
			colour(out, i, j, 't')
			i, st.tag = j, true
		default:
			i++
		}
	}
	return st
}

// paintCSS colours selectors outside braces and properties inside them.
func paintCSS(line []rune, out []byte, st lexer) lexer {
	value := false // after the colon of a declaration
	for i := 0; i < len(line); {
		r := line[i]
		switch {
		case st.comment != "" || starts(line, i, "/*"):
			from := i
			if st.comment == "" {
				i += 2
			}
			end := closeAt(line, i, "*/")
			if end < 0 {
				colour(out, from, len(line), 'c')
				st.comment = "*/"
				return st
			}
			colour(out, from, end, 'c')
			i, st.comment = end, ""
		case r == '"' || r == '\'':
			i = quoted(line, out, i)
		case r == '{':
			st.depth, value = st.depth+1, false
			i++
		case r == '}':
			st.depth, value = max(0, st.depth-1), false
			i++
		case r == ';':
			value = false
			i++
		case r == ':' && st.depth > 0:
			value = true
			i++
		case r == '@':
			j := i + 1
			for j < len(line) && nameRune(line[j]) {
				j++
			}
			colour(out, i, j, 'k')
			i = j
		case value && (r == '#' || (r >= '0' && r <= '9')):
			j := i + 1
			for j < len(line) && (wordRune(line[j]) || line[j] == '.' || line[j] == '%') {
				j++
			}
			colour(out, i, j, 'n')
			i = j
		default:
			j := i + 1
			if nameRune(r) && r != ':' {
				for j < len(line) && nameRune(line[j]) && (st.depth == 0 || line[j] != ':') {
					j++
				}
			}
			switch {
			case st.depth == 0 && r != ' ' && r != ',':
				colour(out, i, j, 'l')
			case !value && st.depth > 0 && wordRune(r) || !value && r == '-':
				colour(out, i, j, 'r')
			}
			i = j
		}
	}
	return st
}
