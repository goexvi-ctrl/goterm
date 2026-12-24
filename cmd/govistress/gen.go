package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// The generator makes steps: each is a string of keys, or a special step that
// starts with a NUL byte ("\x00resize R C", "\x00signal NAME", "\x00sleep MS").

type gen struct {
	r *rand.Rand
	// diff leaves out what differs from nvi by decision (govi's
	// NVI_OPERATIONS_DIVERGENCES.md): search addresses (D077) and a c or C
	// with a count (D253).
	diff bool
}

func (g *gen) pick(s ...string) string { return s[g.r.IntN(len(s))] }
func (g *gen) chance(p float64) bool   { return g.r.Float64() < p }

var words = []string{"alpha", "beta", "foo", "bar", "x", "a.b", "(paren)", "{cb}", "[br]", "  ", "\t",
	"end.", "What?", "Yes!", "0x1f", "-17", "99", "it's", "\"q\"", "a,b;c", "/*", "*/", "#if", "#endif", ".SH", ".PP",
	"the", "quick", "\\", "&", "~", "$", "^"}

var uniWords = []string{"é", "e\u0301", "日本語", "👩‍👩‍👧", "🇺🇸", "ﬁ", "\u200b", "ß", "Ω", "🙂", "한글", "\u00a0", "עברית", "a\u0300\u0301\u0302", "🏽", "\ufeff", "İ"}

func (g *gen) word(uni bool) string {
	if uni && g.chance(0.3) {
		return uniWords[g.r.IntN(len(uniWords))]
	}
	return words[g.r.IntN(len(words))]
}

func (g *gen) line(uni bool) string {
	n := g.r.IntN(9)
	if g.chance(0.08) {
		n = 20 + g.r.IntN(150)
	}
	var b strings.Builder
	for i := 0; i < n; i++ {
		if i > 0 && g.chance(0.8) {
			b.WriteByte(' ')
		}
		b.WriteString(g.word(uni))
	}
	return b.String()
}

func (g *gen) file(uni bool) string {
	n := g.r.IntN(60)
	switch {
	case g.chance(0.1):
		n = 0
	case g.chance(0.15):
		n = 1
	case g.chance(0.1):
		n = 500
	}
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString(g.line(uni))
		b.WriteByte('\n')
	}
	return b.String()
}

func (g *gen) count() string {
	if g.chance(0.7) {
		return ""
	}
	return g.pick("1", "2", "3", "4", "5", "7", "10", "12", "33", "100")
}

func (g *gen) char(uni bool) string {
	if uni && g.chance(0.2) {
		return g.pick("é", "日", "🙂")
	}
	return g.pick("a", "e", "b", " ", "(", ")", "x", ".", "o", "}", "1", "\"")
}

func (g *gen) reg() string {
	if g.chance(0.75) {
		return ""
	}
	return "\"" + g.pick("a", "b", "A", "B", "c", "1", "2", "9")
}

func (g *gen) motion(uni bool) string {
	switch g.r.IntN(12) {
	case 0:
		return g.pick("f", "F", "t", "T") + g.char(uni)
	case 1:
		return "/" + g.re() + "\r"
	case 2:
		return "?" + g.re() + "\r"
	case 3:
		return "'" + g.pick("a", "b", "'")
	case 4:
		return "`" + g.pick("a", "b", "`")
	case 5:
		return g.pick("G", "1G", "H", "M", "L", "+", "-", "_", "n", "N", ";", ",")
	case 6:
		return g.pick("(", ")", "{", "}", "[[", "]]", "%", "|", "\x01")
	}
	return g.pick("h", "j", "k", "l", "w", "W", "b", "B", "e", "E", "0", "$", "^", " ", "\r", "\x0e", "\x10")
}

func (g *gen) re() string {
	return g.pick("a", "foo", "b*", "^", "$", "^$", "[a-z]", "\\<a", "a\\>", ".", ".*", "x*", "\\(a\\)b\\1", "[^ ]*", "\\.", "e\\{2\\}", "~", "(", "日", "é")
}

func (g *gen) text(uni, ctl bool) string {
	var b strings.Builder
	for i := g.r.IntN(5); i >= 0; i-- {
		switch {
		case g.chance(0.12):
			b.WriteByte('\r')
		case ctl && g.chance(0.25):
			b.WriteString(g.pick("\x17", "\x15", "\x08", "\x7f", "\x14", "\x04", "0\x04", "^\x04", "\x16\x01", "\x16\x1b", "\t", "\x18e9", "\x16u"))
		default:
			b.WriteString(g.word(uni))
			b.WriteByte(' ')
		}
	}
	return b.String()
}

func (g *gen) insert(uni bool) string {
	if g.diff {
		return g.pick("", "", "3", "12") + g.pick("i", "a", "A", "I", "o", "O", "R") + g.text(uni, true) + "\x1b"
	}
	return g.count() + g.pick("i", "a", "A", "I", "o", "O", "R", "s", "S", "C", "cc") + g.text(uni, true) + "\x1b"
}

func (g *gen) edit(uni bool) string {
	switch g.r.IntN(14) {
	case 0, 1, 2:
		return g.insert(uni)
	case 3, 4:
		return g.reg() + g.count() + g.pick("d", "y", ">", "<", "d") + g.count() + g.motion(uni)
	case 5:
		if g.diff {
			return g.reg() + "c" + g.pick("w", "e", "b", "$", "0", "c", "l", "fa", "t.", "W") + g.text(uni, false) + "\x1b"
		}
		return g.reg() + g.count() + "c" + g.motion(uni) + g.text(uni, true) + "\x1b"
	case 6:
		return g.reg() + g.count() + g.pick("dd", "yy", ">>", "<<", "D", "x", "X", "Y", "J", "~")
	case 7:
		return g.reg() + g.count() + g.pick("p", "P")
	case 8:
		return g.count() + "r" + g.char(uni)
	case 9:
		return g.count() + "."
	case 10:
		return "m" + g.pick("a", "b")
	case 11:
		return g.count() + "#" + g.pick("+", "-", "#")
	case 12:
		return g.pick("&", "U", "J", "~", "u")
	}
	return g.count() + g.motion(uni)
}

func (g *gen) addr() string {
	a := func() string {
		if g.diff {
			return g.pick("1", "2", "3", "5", ".", "$", "'a", "'b", ".+1", ".-1", "$-2", "+", "-", "10")
		}
		return g.pick("1", "2", "3", "5", ".", "$", "'a", "'b", "/a/", "?b?", ".+1", ".-1", "$-2", "+", "-", "10")
	}
	switch g.r.IntN(5) {
	case 0:
		return ""
	case 1:
		return "%"
	case 2:
		return a()
	}
	return a() + g.pick(",", ",", ";") + a()
}

func (g *gen) sub() string {
	rep := g.pick("", "X", "&&", "[&]", "\\1", "\\u&", "\\U&\\E", "~", "a\x16\rb", "日", "\\\\", "%")
	return "s/" + g.re() + "/" + rep + "/" + g.pick("", "g", "g", "3")
}

// exEdit is an ex command that changes the current buffer only.
func (g *gen) exEdit() string {
	c := ""
	switch g.r.IntN(12) {
	case 0, 1, 2:
		c = g.addr() + g.sub()
	case 3:
		c = g.addr() + g.pick("m", "t", "co") + g.pick("0", "1", "$", ".", "'a", "3")
	case 4:
		c = g.addr() + g.pick("d", "d a", "y", "y b", "j", "j!", ">", "<", ">>", "k a", "pu", "0pu", "d3")
	case 5, 6:
		c = g.addr() + g.pick("g", "g", "v", "g!") + "/" + g.re() + "/" + g.pick(
			"d", "s/a/b/", "s/$/X/", "m0", "t.", "t0", "j", ">", "s/a/b/|d", "-1j", "norm", "k a", "+1d", "y A", "pu")
	case 7:
		c = g.pick("u", "&", "~", "=", "undo")
	case 8:
		if g.r.IntN(2) == 0 {
			return g.scroll()
		}
		c = g.pick("", ".", "1", "$") + g.pick("p", "l", "#", "nu")
	case 9:
		c = g.addr()
		if c == "" {
			c = "." // without an address the program would read the keys
		}
		c += g.pick("!sort", "!cat", "!tr a-z A-Z", "!cat -n", "!true", "!false", "!sort -r")
	case 10:
		c = g.pick("@a", "*a", "@b", "@@", "@")
	case 11:
		c = g.addr() + "s/a/\\\x16\r/" // a quoted return in the replacement
	}
	return ":" + c + "\r"
}

func (g *gen) option() string {
	b := []string{"altwerase", "autoindent", "autoprint", "beautify", "edcompatible", "errorbells", "expandtab", "extended",
		"flash", "iclower", "ignorecase", "leftright", "list", "magic", "number", "octal", "prompt", "remap", "ruler",
		"searchincr", "showmatch", "showmode", "terse", "tildeop", "ttywerase", "verbose", "wrapscan", "windowname", "inverseerrors", "comment", "combined"}
	switch g.r.IntN(3) {
	case 0:
		return "set " + g.pick("tabstop", "shiftwidth", "wraplen", "wrapmargin", "sidescroll", "scroll", "window", "report",
			"hardtabs", "taglength", "matchtime", "keytime", "escapetime", "undolevels", "columns", "lines") + "=" +
			g.pick("0", "1", "2", "3", "4", "8", "16", "20", "79", "80", "200", "1000")
	case 1:
		return "set no" + b[g.r.IntN(len(b))]
	}
	return "set " + b[g.r.IntN(len(b))]
}

func (g *gen) scroll() string {
	return g.count() + g.pick("\x06", "\x02", "\x04", "\x15", "\x05", "\x19", "z\r", "z.", "z-", "z+", "z^", "G", "1G", "H", "L", "M")
}

func (g *gen) resize() string {
	return fmt.Sprintf("\x00resize %d %d", 1+g.r.IntN(50), 1+g.r.IntN(130))
}

// wild is a step that may leave the buffer, the screen or the mode.
func (g *gen) wild(uni bool) string {
	switch g.r.IntN(16) {
	case 0:
		return ":" + g.pick("E", "Vs", "vsplit", "Vi", "Ex", "N", "Next", "Vs f2", "E f2", "E nofile") + "\r"
	case 1:
		return g.pick("\x17", ":bg\r", ":fg\r", ":Fg\r", ":resize +3\r", ":resize -3\r", ":resize 5\r", ":q!\r")
	case 2:
		return ":" + g.pick("e! f2", "e! f1", "e #", "e! #", "n!", "n! f1 f2", "rew!", "prev!", "args", "f new", "f", "w! out", "r f2", "0r f2", "r nofile", "w >> out", "1,3w! part", "wn!", "e! +5 f1") + "\r"
	case 3:
		return ":" + g.pick("ab foo barbar baz", "una foo", "map Z dwP", "map! ;; \x16\x1b", "map", "ab", "di b", "di t", "di s", "unm Z", "map #1 dd", "map q @a", "map x xx", "map! a b", "map! b a", "map j jx") + "\r"
	case 4:
		return ":" + g.pick("ta alpha", "ta nosuch", "tagn", "tagp", "tagt", "tagpop", "tagpop!") + "\r"
	case 5:
		return "Q" + g.pick("1,3p", "a\rnew line\r.", "set all", "%d", "$", "g/a/p", "=", "z", "i\r.", "1,2c\rzz\r.", "\x04", "bogus") + "\rvi\r"
	case 6:
		return ":set cedit=\x16\x0b\r:" + g.pick("s/a/b/", "", "1,") + "\x0b" + g.pick("k\r", "\x1bdd\r", "ihello\x1b", ":q\r", ":q!\r", "dGi1\x1b\r")
	case 7:
		return g.pick("@a", "@b", "@@", "\"ayy@a", "\"add", "\"bdw", "5@a", "*a")
	case 8:
		return g.resize()
	case 9:
		return ":" + g.pick("!echo hi", "!cat f1", "!!", "r !echo x", "w !cat", "sh", "!sleep 0.2", "r !cat f2", "!exit 3", "!yes | head -500") + "\r"
	case 10:
		return ":" + g.option() + "\r"
	case 11:
		return ":" + g.pick("so rc", "exu", "viu", "help", "ve", "di b", "set all", "set", "mk! out.rc", "pre", "viu j", "exu s") + "\r" + g.pick("", " ", "q", "\r", ":")
	case 12:
		return g.pick("\x03", "\x0c", "\x07", "\x12", "\x1d", "\x1e", "\x1a", "\x1c", "\x14", "\x00sleep 30")
	case 13: // raw noise
		n := 1 + g.r.IntN(24)
		b := make([]byte, n)
		for i := range b {
			if g.chance(0.6) {
				b[i] = byte(32 + g.r.IntN(95))
			} else {
				b[i] = byte(g.r.IntN(128))
				if b[i] == 0x1b && !*known {
					b[i] = 3
				}
			}
		}
		if b[0] == 0 {
			b[0] = 1
		}
		if g.chance(0.3) && *known {
			b[g.r.IntN(n)] |= 0x80 // not UTF-8
		}
		return string(b)
	case 14:
		return g.count() + g.pick("\x1b[A", "\x1b[B", "\x1b[C", "\x1b[D", "\x1b[5~", "\x1b[6~", "\x1b[2~", "\x1b[3~", "\x1b[H", "\x1b[F", "\x1bOA", "\x1b[200~paste\rtext\x1b[201~", "\x1b[999;999R", "\x1b[<0;5;5M", "\x1b]11;rgb:ff/ff/ff\a")
	}
	return g.pick("i", "a", ":", "/", "?", "!", "!!", "!G", "!}", "\"", "d", "c", "y", "m", "'", "Z", "z", "g", "[", "]", "q") // left pending
}
