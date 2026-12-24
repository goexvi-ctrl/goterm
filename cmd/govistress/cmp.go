package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// keyList is a repeatable flag of Go-quoted (without the quotes) key strings.
type keyList []string

func (k *keyList) String() string { return "" }
func (k *keyList) Set(s string) error {
	v, err := strconv.Unquote(`"` + s + `"`)
	*k = append(*k, v)
	return err
}

// compare sends the same steps to govi and nvi, waiting gap between them, and
// prints both screens and the files both write.
func compare(file, exinit string, keys []string, gap time.Duration, rows, cols int) {
	f, err := strconv.Unquote(`"` + file + `"`)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	s := &Session{Mode: "redraw", Rows: rows, Cols: cols, File: f, Exinit: exinit, Steps: keys}
	for _, bin := range []string{*nviBin, *goviBin} {
		if *only != "" && !strings.HasSuffix(bin, "/"+*only) {
			continue
		}
		fmt.Println("--", bin[strings.LastIndex(bin, "/")+1:])
		r, err := start(s, bin)
		if err != nil {
			fmt.Println(bin, err)
			if r != nil {
				d, x := r.died()
				fmt.Println(r.screen(), x, d)
				r.close()
			}
			continue
		}
		for _, k := range keys {
			r.step(k)
			time.Sleep(gap)
		}
		r.quiet()
		row, col := r.t.Cursor()
		sc := strings.TrimRight(r.screen(), "\n")
		var b strings.Builder
		for _, l := range strings.Split(sc, "\n") {
			if l != "~" {
				b.WriteString("  |" + l + "\n")
			}
		}
		d, x := r.died()
		out, ok := "", false
		if !x && !*nowrite {
			out, ok = r.write(3 * time.Second)
		}
		fmt.Printf("%s: cursor %d,%d bell %d exited %v %s\n%s  file(%v) %.700q\n", bin[strings.LastIndex(bin, "/")+1:], row, col, r.t.Bell, x, d, b.String(), ok, out)
		r.close()
	}
}
