// Command govistress tries to make govi fail. It runs govi on goterm's
// headless terminal with long random sessions and checks things that must hold
// whatever the keys were:
//
//	monkey  govi neither dies nor stops answering
//	undo    undoing everything gives back the original file, and redoing
//	        everything gives back the edited one
//	redraw  the screen govi built up step by step is the one ^L paints
//	diff    nvi, given the same keys, writes the same file
//
// A failing session is saved as JSON, and -min shrinks it to few steps.
// govi runs under sandbox-exec(1): it can write only below the work directory
// and start only a few harmless programs, since random keys can be a :! or :w.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/goexvi-ctrl/goterm"
)

var (
	goviBin = flag.String("govi", "/usr/local/bin/govi", "govi under test")
	nviBin  = flag.String("nvi", "/private/tmp/nvi-oracle/vi", "nvi oracle")
	work    = flag.String("work", "/private/tmp/govistress", "work directory")
	mode    = flag.String("mode", "monkey", "monkey, undo, redraw or diff")
	num     = flag.Int("n", 100, "sessions")
	seed0   = flag.Uint64("seed", 1, "first seed")
	par     = flag.Int("j", 8, "sessions at once")
	steps   = flag.Int("steps", 40, "steps per session")
	uni     = flag.Bool("uni", false, "use non-ASCII text")
	replay  = flag.String("replay", "", "run a saved session")
	minim   = flag.Bool("min", false, "shrink the failures")
	show    = flag.Bool("show", false, "print the screen after each step (replay)")
	edargs  = flag.String("args", "f1", "the editor's arguments")
	prep    = flag.String("prep", "", "shell command to run in the editor's directory first")
	wrap    = flag.String("wrap", "", "shell command to run before the editor in its process (ulimit)")
	only    = flag.String("only", "", "compare: only this editor (govi or vi)")
	nowrite = flag.Bool("nowrite", false, "compare: do not write the file at the end")
	known   = flag.Bool("known", false, "also make the keys known to fail on 2026-12-24 (invalid UTF-8, <Esc>X, a first 2.)")
	noex    = flag.Bool("noex", false, "no ex commands in undo, redraw and diff")
)

// A Session is all it takes to run one test again.
type Session struct {
	Mode       string
	Seed       uint64
	Rows, Cols int
	File       string
	Exinit     string
	Steps      []string
	Kind       string // what failed
	Detail     string
}

var serial atomic.Int64

func profile(dir string) string {
	return fmt.Sprintf(`(version 1)(allow default)(deny network*)(deny signal)(allow signal (target same-sandbox))
(deny file-write*)(allow file-write* (subpath %q) (literal "/dev/null") (literal "/dev/tty") (literal "/dev/ptmx") (regex #"^/dev/ttys"))
(deny process-exec)(allow process-exec (literal %q) (literal %q) (literal "/bin/sh") (literal "/bin/bash") (literal "/bin/cat") (literal "/usr/bin/sort")
 (literal "/usr/bin/tr") (literal "/usr/bin/true") (literal "/usr/bin/false") (literal "/bin/sleep") (literal "/usr/bin/yes") (literal "/usr/bin/head") (literal "/usr/bin/infocmp") (literal "/bin/echo"))`,
		dir, *goviBin, *nviBin)
}

type run struct {
	t   *goterm.Term
	dir string
	s   *Session
	n   int
}

func start(s *Session, bin string) (*run, error) {
	dir := filepath.Join(*work, fmt.Sprintf("s%d", serial.Add(1)))
	os.RemoveAll(dir)
	for _, d := range []string{"home", "tmp", "rec", "d"} {
		os.MkdirAll(filepath.Join(dir, d), 0o700)
	}
	d := filepath.Join(dir, "d")
	os.WriteFile(d+"/f1", []byte(s.File), 0o644)
	os.WriteFile(d+"/f2", []byte("second file\nalpha beta\n\tline three\n"), 0o644)
	os.WriteFile(d+"/rc", []byte("set number\n1\n"), 0o644)
	os.WriteFile(d+"/tags", []byte("alpha\tf2\t/^alpha/\nbeta\tf1\t1\n"), 0o644)
	if *prep != "" {
		c := exec.Command("/bin/bash", "-c", *prep)
		c.Dir = d
		if out, err := c.CombinedOutput(); err != nil {
			fmt.Printf("prep: %v %s\n", err, out)
		}
	}
	t := goterm.New(s.Rows, s.Cols)
	t.Dir = d
	t.Env = []string{"HOME=" + dir + "/home", "TMPDIR=" + dir + "/tmp", "GOTERM_ORACLE_PRESERVE=" + dir + "/rec",
		"SHELL=/bin/sh", "EXINIT=" + s.Exinit, "NEXINIT=", "LC_ALL=en_US.UTF-8", "PATH=/bin:/usr/bin", "GOTRACEBACK=all"}
	r := &run{t: t, dir: dir, s: s}
	av := append([]string{"-p", profile(dir), bin}, strings.Fields(*edargs)...)
	name := "/usr/bin/sandbox-exec"
	if *wrap != "" { // e.g. ulimit -f 1
		av = append([]string{"-c", *wrap + `; exec "$@"`, "sh", name}, av...)
		name = "/bin/sh"
	}
	if err := t.Start(name, av...); err != nil {
		return nil, err
	}
	ok := t.WaitFor(8*time.Second, func(sc []string) bool { return strings.TrimSpace(strings.Join(sc, "")) != "" })
	if !ok {
		return r, fmt.Errorf("no first screen")
	}
	t.WaitQuiet(40*time.Millisecond, 2*time.Second)
	return r, nil
}

func (r *run) close() {
	r.t.Close()
	os.RemoveAll(r.dir)
}

func (r *run) step(st string) {
	if !strings.HasPrefix(st, "\x00") {
		r.t.Send([]byte(st))
		return
	}
	var name string
	var a, b int
	fmt.Sscan(st[1:], &name, &a, &b)
	switch name {
	case "resize":
		r.t.Resize(a, b)
	case "sh": // a shell command of ours, in the editor's directory
		c := exec.Command("/bin/bash", "-c", st[4:])
		c.Dir = r.t.Dir
		c.Env = append(os.Environ(), fmt.Sprintf("PID=%d", r.t.Pid()), "REC="+r.dir+"/rec")
		out, err := c.CombinedOutput()
		if len(out) > 0 || err != nil {
			fmt.Printf("  sh: %s", out)
			if err != nil {
				fmt.Printf(" (%v)", err)
			}
			fmt.Println()
		}
	case "hangup":
		r.t.Hangup()
	case "wait":
		r.t.WaitQuiet(time.Duration(a)*time.Millisecond, 120*time.Second)
	case "screen":
		row, col := r.t.Cursor()
		fmt.Printf("  screen %d,%d:\n", row, col)
		for _, l := range r.t.Dump() {
			if l != "~" {
				fmt.Println("  |" + l)
			}
		}
	case "time": // how long until the output settles
		t0 := time.Now()
		r.t.WaitQuiet(400*time.Millisecond, 120*time.Second)
		fmt.Printf("  took %v\n", time.Since(t0)-400*time.Millisecond)
	case "sleep":
		time.Sleep(time.Duration(a) * time.Millisecond)
	}
}

// quiet waits longer than escapetime (a tenth of a second), for which govi
// holds a lone <Esc>, in the modes that look at the screen after each step.
func (r *run) quiet() {
	d := 25 * time.Millisecond
	if r.s.Mode == "redraw" {
		d = 140 * time.Millisecond
	}
	r.t.WaitQuiet(d, 6*time.Second)
}

// write makes the editor write its buffer and returns the text. It is also the
// proof that the editor still answers.
func (r *run) write(timeout time.Duration) (string, bool) {
	r.n++
	p := filepath.Join(r.dir, fmt.Sprintf("w%d", r.n))
	os.Remove(p)
	r.t.Send([]byte("\x1b:w! " + p + "\r"))
	var last int64 = -1
	for end := time.Now().Add(timeout); time.Now().Before(end); time.Sleep(4 * time.Millisecond) {
		if r.t.Exited(0) != nil {
			return "", false
		}
		if fi, err := os.Stat(p); err == nil {
			if fi.Size() == last {
				r.quiet()
				// On a narrow screen the message may end in "Press any key":
				// ^L answers that, and is harmless otherwise.
				r.t.Send([]byte("\x0c"))
				r.quiet()
				b, _ := os.ReadFile(p)
				return string(b), true
			}
			last = fi.Size()
			time.Sleep(12 * time.Millisecond)
		}
	}
	return "", false
}

func (r *run) screen() string { return strings.Join(r.t.Dump(), "\n") }

// died describes how the editor ended, or "" if it runs or ended normally.
func (r *run) died() (string, bool) {
	ps := r.t.Exited(0)
	if ps == nil {
		return "", false
	}
	time.Sleep(50 * time.Millisecond)
	raw := string(r.t.RawTail())
	for _, m := range []string{"panic: ", "fatal error: ", "goroutine 1 ["} {
		if i := strings.LastIndex(raw, m); i >= 0 {
			if j := strings.Index(raw, "panic: "); j >= 0 {
				i = j
			}
			return "crash: " + raw[i:min(len(raw), i+3500)], true
		}
	}
	if ws, ok := ps.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return "killed by " + ws.Signal().String(), true
	}
	return "", true
}

func make1(m string, seed uint64) (s *Session) {
	g := &gen{r: rand.New(rand.NewPCG(seed, 77)), diff: m == "diff"}
	if m == "diff" {
		defer func() {
			if s.File == "" {
				s.File = "one line\n" // an empty file has its own decided differences
			}
		}()
	}
	s = &Session{Mode: m, Seed: seed, Rows: 8 + g.r.IntN(30), Cols: 20 + g.r.IntN(90), File: g.file(*uni)}
	if g.chance(0.4) {
		s.Rows, s.Cols = 24, 80
	}
	var o []string
	if m != "diff" {
		for i := g.r.IntN(4); i > 0; i-- {
			o = append(o, g.option())
		}
	}
	s.Exinit = strings.Join(append(o, "set noflash"), "|")
	if !*known && m != "undo" {
		s.Steps = append(s.Steps, "~") // so that a first "2." has a command to repeat
	}
	for len(s.Steps) < *steps {
		var st string
		x := g.r.Float64()
		ex := !*noex
		switch m {
		case "monkey":
			switch {
			case x < 0.35:
				st = g.edit(*uni)
			case x < 0.5:
				st = g.exEdit()
			case x < 0.6:
				st = g.scroll()
			default:
				st = g.wild(*uni)
			}
		case "undo", "diff":
			switch {
			case ex && x < 0.3:
				st = g.exEdit()
			case m == "diff" && x < 0.4:
				st = g.scroll()
			default:
				st = g.edit(*uni)
			}
		case "redraw":
			switch {
			case x < 0.45:
				st = g.edit(*uni)
			case ex && x < 0.6:
				st = g.exEdit()
			case x < 0.85:
				st = g.scroll()
			case x < 0.95:
				st = ":" + g.option() + "\r"
			default:
				st = g.resize()
			}
		}
		if m == "undo" && (st == "u" || st == "U" || st == ":u\r" || st == ":undo\r") {
			continue // they turn the direction of the undo under test
		}
		// In a burst, <Esc> and one of these reads as a function key (D548) or
		// as the start of a control string.
		if !*known && st != "" && strings.ContainsRune("O[X]^_NP\\", rune(st[0])) {
			st = "0" + st
		}
		s.Steps = append(s.Steps, st)
	}
	return s
}

func exec1(s *Session) (kind, detail string) {
	defer func() {
		if e := recover(); e != nil {
			kind, detail = "harness", fmt.Sprint(e)
		}
	}()
	r, err := start(s, *goviBin)
	if r != nil {
		defer r.close()
	}
	if err != nil {
		if d, x := r.died(); x {
			return "crash", d
		}
		return "nostart", err.Error() + "\n" + r.screen()
	}
	dead := func() bool {
		d, x := r.died()
		if d != "" {
			kind, detail = "crash", d
		}
		return x
	}
	hang := func(where string) {
		pid := r.t.Pid()
		var ru0, ru1 float64 = cpu(pid), 0
		time.Sleep(time.Second)
		ru1 = cpu(pid)
		k := "stuck"
		if ru1-ru0 > 0.5 {
			k = "hang"
		}
		kind, detail = k, fmt.Sprintf("%s: cpu %.2fs in 1s\n%s\n%s", where, ru1-ru0, r.screen(), sample(pid))
	}
	switch s.Mode {
	case "monkey":
		for i, st := range s.Steps {
			r.step(st)
			if i%4 == 3 {
				r.quiet()
				if dead() {
					return
				}
			}
			if *show {
				r.quiet()
				fmt.Printf("--- %d %q\n%s\n", i, st, r.screen())
			}
		}
		if dead() {
			return
		}
		// Get back to command mode from wherever the keys led.
		for i, k := range []string{"", "\x04", "\x03\x03\x04exit\r", "\x03\x1b\x1b", "\r\x1b\x1b", ".\rvi\r\x1b", "\x03\x1b:q!\r", "\x03\x1b\x1b:unm : \r:set nosecure noro\r"} {
			r.t.Send([]byte("\x1b" + k))
			r.quiet()
			if _, ok := r.write(time.Duration(2+i) * time.Second); ok {
				return "", ""
			}
			if dead() || r.t.Exited(0) != nil {
				return
			}
		}
		hang("after all steps")
	case "undo":
		for _, st := range s.Steps {
			r.step(st)
		}
		r.quiet()
		a, ok := r.write(10 * time.Second)
		if !ok {
			if !dead() {
				hang("first write")
			}
			return
		}
		all := func() (string, bool) {
			r.t.Send([]byte("u"))
			for i := 0; i < 6; i++ {
				r.t.Send([]byte(strings.Repeat(".", 50)))
				r.quiet()
			}
			return r.write(10 * time.Second)
		}
		b, ok := all()
		if !ok {
			if !dead() {
				hang("write after undo")
			}
			return
		}
		// An emptied buffer is one empty line, in nvi too.
		if b != s.File && (s.File != "" || b != "\n") {
			return "undo", diffText("original", s.File, "after undo", b)
		}
		c, ok := all()
		if !ok {
			if !dead() {
				hang("write after redo")
			}
			return
		}
		if c != a && a != s.File && s.File != "" {
			return "redo", diffText("before undo", a, "after redo", c)
		}
	case "redraw":
		for i, st := range s.Steps {
			r.step(st)
			r.quiet()
			if dead() {
				return
			}
			r.t.Send([]byte("\x1b")) // leaves a pending command or "Press any key"
			r.quiet()
			r.t.Send([]byte("\x1b"))
			r.quiet()
			a := r.t.Dump()
			ar, ac := r.t.Cursor()
			r.t.Send([]byte("\x0c"))
			r.quiet()
			b := r.t.Dump()
			br, bc := r.t.Cursor()
			if *show {
				fmt.Printf("--- %d %q\n%s\n", i, st, strings.Join(a, "\n"))
			}
			if len(a) > 1 && len(b) == len(a) {
				x, y := strings.Join(a[:len(a)-1], "\n"), strings.Join(b[:len(b)-1], "\n")
				if x != y || ar != br || ac != bc {
					// Look twice: the output may have been late.
					time.Sleep(150 * time.Millisecond)
					r.t.Send([]byte("\x0c"))
					r.t.WaitQuiet(100*time.Millisecond, 3*time.Second)
					b = r.t.Dump()
					br, bc = r.t.Cursor()
					y = strings.Join(b[:len(b)-1], "\n")
					if x != y || ar != br || ac != bc {
						return "redraw", fmt.Sprintf("step %d %q cursor %d,%d then %d,%d\n%s", i, st, ar, ac, br, bc, diffText("built up", x, "after ^L", y))
					}
				}
			}
		}
		if _, ok := r.write(5 * time.Second); !ok && !dead() {
			hang("last write")
		}
	case "diff":
		q, err := start(s, *nviBin)
		if q != nil {
			defer q.close()
		}
		if err != nil {
			return "", ""
		}
		for i, st := range s.Steps {
			r.step(st)
			q.step(st)
			if *show {
				r.quiet()
				q.quiet()
				fmt.Printf("--- %d %q\n%s\n--- nvi\n%s\n", i, st, r.screen(), q.screen())
			} else if i%5 == 4 {
				r.quiet()
				q.quiet()
			}
		}
		r.quiet()
		q.quiet()
		a, ok := r.write(6 * time.Second)
		if !ok {
			if !dead() {
				hang("write")
			}
			return
		}
		b, ok := q.write(6 * time.Second)
		if !ok {
			return "", "" // nvi crashed or is stuck; it has known crashes
		}
		if a != b {
			return "diff", diffText("nvi", b, "govi", a)
		}
	}
	return
}

func diffText(an, a, bn, b string) string {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	var o strings.Builder
	n := 0
	for i := 0; i < max(len(x), len(y)) && n < 6; i++ {
		l, m := "<none>", "<none>"
		if i < len(x) {
			l = fmt.Sprintf("%q", x[i])
		}
		if i < len(y) {
			m = fmt.Sprintf("%q", y[i])
		}
		if l != m {
			fmt.Fprintf(&o, "line %d\n  %s: %.300s\n  %s: %.300s\n", i+1, an, l, bn, m)
			n++
		}
	}
	return o.String()
}

// shrink removes steps, file lines and options while the same kind of failure
// remains.
func shrink(s *Session) *Session {
	best := *s
	runs := 0
	var fail int
	if n, _ := fmt.Sscanf(s.Detail, "step %d ", &fail); n == 1 && s.Kind == "redraw" && fail < len(s.Steps) {
		best.Steps = s.Steps[:fail+1]
	}
	same := func(c Session) bool {
		if runs++; runs > 120 {
			return false
		}
		for try := 0; try < 1; try++ {
			if k, d := exec1(&c); k == s.Kind && (k != "crash" || crashSig(d) == crashSig(s.Detail)) {
				c.Kind, c.Detail = k, d
				best = c
				return true
			}
		}
		return false
	}
	cut := func(n int, mk func(lo, hi int) (Session, bool)) {
		for sz := n / 2; sz >= 1; sz /= 2 {
			for lo := 0; ; {
				c, ok := mk(lo, lo+sz)
				if !ok {
					break
				}
				if !same(c) {
					lo += sz
				}
			}
		}
	}
	cutSteps := func() {
		cut(max(2, len(best.Steps)), func(lo, hi int) (Session, bool) {
			c := best
			if lo >= len(c.Steps) {
				return c, false
			}
			c.Steps = append(append([]string(nil), c.Steps[:lo]...), c.Steps[min(hi, len(c.Steps)):]...)
			return c, true
		})
	}
	cutSteps()
	cut(strings.Count(best.File, "\n")+1, func(lo, hi int) (Session, bool) {
		c := best
		l := strings.SplitAfter(c.File, "\n")
		if lo >= len(l) || c.File == "" {
			return c, false
		}
		c.File = strings.Join(append(append([]string(nil), l[:lo]...), l[min(hi, len(l)):]...), "")
		return c, c.File != best.File
	})
	cut(8, func(lo, hi int) (Session, bool) {
		c := best
		l := strings.Split(c.Exinit, "|")
		if lo >= len(l) || c.Exinit == "" {
			return c, false
		}
		c.Exinit = strings.Join(append(append([]string(nil), l[:lo]...), l[min(hi, len(l)):]...), "|")
		return c, true
	})
	if best.Rows != 24 || best.Cols != 80 {
		c := best
		c.Rows, c.Cols = 24, 80
		same(c)
	}
	cutSteps()
	return &best
}

// crashSig is the first line of a crash and the innermost govi function.
func crashSig(d string) string {
	l := strings.Split(strings.ReplaceAll(d, "\r", ""), "\n")
	sig := l[0]
	for i, x := range l {
		if i > 0 && strings.HasPrefix(x, "govi/") {
			if p := strings.LastIndex(x, "("); p > 0 {
				x = x[:p]
			}
			return sig + " @ " + x
		}
	}
	return sig
}

func save(s *Session) string {
	d := filepath.Join(*work, "fail")
	os.MkdirAll(d, 0o755)
	p := filepath.Join(d, fmt.Sprintf("%s-%s-%d.json", s.Mode, s.Kind, s.Seed))
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	e.Encode(s)
	os.WriteFile(p, b.Bytes(), 0o644)
	return p
}

func main() {
	var keys keyList
	flag.Var(&keys, "k", "compare: keys to send (Go escapes; repeatable)")
	file := flag.String("file", "alpha beta\\ngamma delta\\nthird line\\n", "compare: file text (Go escapes)")
	exinit := flag.String("exinit", "set noflash", "compare: EXINIT")
	gap := flag.Duration("gap", 0, "compare: pause between keys")
	rows := flag.Int("rows", 12, "compare: screen rows")
	cols := flag.Int("cols", 70, "compare: screen columns")
	flag.Parse()
	if len(keys) > 0 {
		os.MkdirAll(*work, 0o755)
		compare(*file, *exinit, keys, *gap, *rows, *cols)
		return
	}
	os.MkdirAll(*work, 0o755)
	if *replay != "" {
		b, err := os.ReadFile(*replay)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		s := new(Session)
		json.Unmarshal(b, s)
		k, d := exec1(s)
		fmt.Printf("%s\n%s\n", k, d)
		return
	}
	var wg sync.WaitGroup
	seeds := make(chan uint64)
	var mu sync.Mutex
	count := map[string]int{}
	for i := 0; i < *par; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for sd := range seeds {
				s := make1(*mode, sd)
				k, d := exec1(s)
				if k != "" {
					s.Kind, s.Detail = k, d
					if *minim {
						s = shrink(s)
					}
					p := save(s)
					mu.Lock()
					fmt.Printf("== %s seed %d  %s\n   %dx%d file %q\n   exinit %q\n   steps %.900q\n%.900s\n", k, sd, p, s.Rows, s.Cols, trunc(s.File), s.Exinit, s.Steps, s.Detail)
					mu.Unlock()
				}
				mu.Lock()
				count[k]++
				mu.Unlock()
			}
		}()
	}
	for i := 0; i < *num; i++ {
		seeds <- *seed0 + uint64(i)
	}
	close(seeds)
	wg.Wait()
	fmt.Printf("mode %s: %d sessions, %v (\"\" is no failure)\n", *mode, *num, count)
}

func trunc(s string) string { return s[:min(len(s), 300)] }
