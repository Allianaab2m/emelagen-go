package emelagen

import "strings"

// reserved are the words that cannot be identifiers: [kw.reserved] and [kw.future] of the latest
// specification, which may be ahead of the latest release. Avoiding a word that a release does
// not reserve yet only adds `_` to a name; `finally`, `break`, `continue`, `for`, `null`, `nil`
// and `typeof`, for one, are warned about (W1001) until 0.30.
var reserved = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`
		fn type enum error const trait impl effect handler layer import
		pub opaque suspend
		if else match where fail escape use with assert loop
		self Self as
		var return while let mut in do try catch throw async yield defer macro mod
		finally break continue for null nil typeof`) {
		reserved[w] = true
	}
}

// IsReserved reports whether name is a reserved word, or a word reserved for the future.
func IsReserved(name string) bool {
	return reserved[name]
}

// Ident is name with `_` appended when it is a reserved word: `type` is `type_`.
func Ident(name string) string {
	if reserved[name] {
		return name + "_"
	}
	return name
}

// Snake is name in snake_case, for a function, a field or a parameter. A word starts at an
// uppercase letter after a lowercase letter or a digit (`dueAt` is `due_at`), and at the last
// letter of a run of uppercase letters followed by a lowercase one (`HTTPStatus` is
// `http_status`). Any character other than an ASCII letter or digit separates words. A name that
// would start with a digit gets `c_` in front (`2fa` is `c_2fa`), since a lower name starts with
// a letter or `_` ([grammar.lex]). Snake does not avoid reserved words: that is Ident.
func Snake(name string) string {
	var b strings.Builder
	rs := []rune(name)
	sep := func() {
		if b.Len() > 0 && !strings.HasSuffix(b.String(), "_") {
			b.WriteByte('_')
		}
	}
	for i, r := range rs {
		switch {
		case isUpper(r):
			if i > 0 {
				prev := rs[i-1]
				nextLower := i+1 < len(rs) && isLower(rs[i+1])
				if isLower(prev) || isDigit(prev) || isUpper(prev) && nextLower {
					sep()
				}
			}
			b.WriteRune(r + ('a' - 'A'))
		case isLower(r) || isDigit(r):
			b.WriteRune(r)
		default:
			sep()
		}
	}
	out := strings.Trim(b.String(), "_")
	if out != "" && isDigit(rune(out[0])) {
		out = "c_" + out
	}
	return out
}

// Pascal is name in PascalCase, for a type, a variant, an effect or a handler: the words of
// Snake, each with its first letter uppercase (`todo_items` and `TODO_ITEMS` are `TodoItems`,
// `2fa` is `C2fa`).
func Pascal(name string) string {
	var b strings.Builder
	for _, w := range strings.Split(Snake(name), "_") {
		if w != "" {
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
	}
	return b.String()
}

// Module is the module name of a file whose name, without `.emel`, is base ([module.name]): each
// part between `_` with its first letter uppercase, and the rest as it is. `json_codec` is
// `JsonCodec`, and a digit right after `_` is kept, so `menu_v1` is `MenuV1` and `http_2` is
// `Http2`. Module does not check that the result is a type name.
func Module(base string) string {
	var b strings.Builder
	for _, w := range strings.Split(base, "_") {
		if w != "" {
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
	}
	return b.String()
}

func isUpper(r rune) bool { return r >= 'A' && r <= 'Z' }
func isLower(r rune) bool { return r >= 'a' && r <= 'z' }
func isDigit(r rune) bool { return r >= '0' && r <= '9' }
