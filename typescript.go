package wayfinder

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// reserved are the words a JavaScript variable can't be named, which
// Wayfinder suffixes, as deleteMethod for a handler named Delete.
var reserved = []string{
	"await", "break", "case", "catch", "class", "const", "continue", "debugger",
	"default", "delete", "do", "else", "enum", "export", "extends", "false",
	"finally", "for", "function", "if", "implements", "import", "in",
	"instanceof", "interface", "let", "new", "null", "package", "private",
	"protected", "public", "return", "static", "super", "switch", "this",
	"throw", "true", "try", "typeof", "var", "void", "while", "with", "yield",
}

var (
	unsafeChars = regexp.MustCompile(`[^\p{L}\p{Nd}_$-]`)
	identifier  = regexp.MustCompile(`^[\p{L}_$][\p{L}\p{Nd}_$]*$`)
	startsWell  = regexp.MustCompile(`^[a-zA-Z_$]`)
)

// safeName returns name as a JavaScript variable name, as Wayfinder's
// TypeScript::safeMethod: other characters become underscores, a name with
// dashes is camel-cased, a reserved word gets suffix ("deleteMethod"), and a
// name that doesn't start with a letter is prefixed with it ("method2fa").
func safeName(name, suffix string) string {
	name = unsafeChars.ReplaceAllString(name, "_")
	if strings.Contains(name, "-") {
		name = camel(name)
	}

	suffix = strings.ToLower(suffix)
	if slices.Contains(reserved, name) {
		return name + upperFirst(suffix)
	}
	if !startsWell.MatchString(name) {
		return suffix + name
	}

	return name
}

// camel camel-cases words separated by dashes, underscores, or spaces, as
// Laravel's Str::camel: "my-package" is "myPackage".
func camel(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' || r == ' ' })
	for i, word := range words {
		words[i] = upperFirst(word)
	}

	return lowerFirst(strings.Join(words, ""))
}

// lowerCamel returns a Go identifier as a JavaScript one: Show is show,
// ShowPDF is showPDF, and an initialism that starts it is lowercased whole,
// as HTMLExport is htmlExport and ID is id.
func lowerCamel(name string) string {
	runes := []rune(name)
	upper := 0
	for upper < len(runes) && unicode.IsUpper(runes[upper]) {
		upper++
	}

	switch {
	case upper == 0:
		return name
	case upper == len(runes):
		return strings.ToLower(name)
	case upper > 1:
		// The last capital starts the next word, as the E of HTMLExport.
		upper--
	}
	for i := range upper {
		runes[i] = unicode.ToLower(runes[i])
	}

	return string(runes)
}

func upperFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)

	return string(unicode.ToUpper(r)) + s[size:]
}

func lowerFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)

	return string(unicode.ToLower(r)) + s[size:]
}

// objectKey returns key as an object literal's key, quoted unless it is an
// identifier or a number.
func objectKey(key string) string {
	if identifier.MatchString(key) || isNumber(key) {
		return key
	}

	return quote(key)
}

func isNumber(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}

	return s == "0" || s[0] != '0'
}

// quote returns s as a single-quoted JavaScript string.
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '\'':
			b.WriteString(`\'`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\u2028':
			b.WriteString(`\u2028`)
		case '\u2029':
			b.WriteString(`\u2029`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('\'')

	return b.String()
}
