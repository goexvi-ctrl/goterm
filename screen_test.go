package goterm

import (
	"testing"

	"github.com/pborman/ansi"
)

func TestColorConstants(t *testing.T) {
	if Black != 0 {
		t.Errorf("Black = %d, want 0", Black)
	}
	if Red != 1 {
		t.Errorf("Red = %d, want 1", Red)
	}
	if Green != 2 {
		t.Errorf("Green = %d, want 2", Green)
	}
	if Yellow != 3 {
		t.Errorf("Yellow = %d, want 3", Yellow)
	}
	if Blue != 4 {
		t.Errorf("Blue = %d, want 4", Blue)
	}
	if Magenta != 5 {
		t.Errorf("Magenta = %d, want 5", Magenta)
	}
	if Cyan != 6 {
		t.Errorf("Cyan = %d, want 6", Cyan)
	}
	if White != 7 {
		t.Errorf("White = %d, want 7", White)
	}
}

func TestOffsetConstants(t *testing.T) {
	if Foreground != 30 {
		t.Errorf("Foreground = %d, want 30", Foreground)
	}
	if Background != 40 {
		t.Errorf("Background = %d, want 40", Background)
	}
	if Bright != 60 {
		t.Errorf("Bright = %d, want 60", Bright)
	}
}

func TestAttrConstants(t *testing.T) {
	tests := []struct {
		name string
		got  uint
		want uint
	}{
		{"NormalAttr", NormalAttr, 0},
		{"BoldAttr", BoldAttr, 1},
		{"FaintAttr", FaintAttr, 2},
		{"ItalicAttr", ItalicAttr, 3},
		{"UnderlineAttr", UnderlineAttr, 4},
		{"SlowBlinkAttr", SlowBlinkAttr, 5},
		{"RapidBlinkAttr", RapidBlinkAttr, 6},
		{"InverseAttr", InverseAttr, 7},
		{"HiddenAttr", HiddenAttr, 8},
		{"StrikethroughAttr", StrikethroughAttr, 9},
		{"BrightAttr", BrightAttr, 10},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %d, want %d", tt.name, tt.got, tt.want)
		}
	}
}

func TestMaskConstants(t *testing.T) {
	tests := []struct {
		name string
		mask uint
		attr uint
	}{
		{"BoldMask", BoldMask, BoldAttr},
		{"FaintMask", FaintMask, FaintAttr},
		{"ItalicMask", ItalicMask, ItalicAttr},
		{"UnderlineMask", UnderlineMask, UnderlineAttr},
		{"SlowBlinkMask", SlowBlinkMask, SlowBlinkAttr},
		{"RapidBlinkMask", RapidBlinkMask, RapidBlinkAttr},
		{"InverseMask", InverseMask, InverseAttr},
		{"HiddenMask", HiddenMask, HiddenAttr},
		{"StrikethroughMask", StrikethroughMask, StrikethroughAttr},
		{"BrightMask", BrightMask, BrightAttr},
	}
	for _, tt := range tests {
		want := uint(1) << (tt.attr - 1)
		if tt.mask != want {
			t.Errorf("%s = %d, want %d", tt.name, tt.mask, want)
		}
	}
}

func TestNew(t *testing.T) {
	s := NewScreen(24, 80)
	if s == nil {
		t.Fatal("NewScreen returned nil")
	}
	if s.Rows != 24 {
		t.Errorf("Rows = %d, want 24", s.Rows)
	}
	if s.Cols != 80 {
		t.Errorf("Cols = %d, want 80", s.Cols)
	}
	if s.Row != 0 {
		t.Errorf("Row = %d, want 0", s.Row)
	}
	if s.Col != 0 {
		t.Errorf("Col = %d, want 0", s.Col)
	}
	if len(s.Lines) != 24 {
		t.Fatalf("len(Lines) = %d, want 24", len(s.Lines))
	}
	for i, line := range s.Lines {
		if len(line) != 80 {
			t.Errorf("len(Lines[%d]) = %d, want 80", i, len(line))
		}
		for j, cell := range line {
			if cell.Value != " " {
				t.Errorf("Lines[%d][%d].Value = %q, want ' '", i, j, cell.Value)
			}
			if cell.Foreground != Black {
				t.Errorf("Lines[%d][%d].Foreground = %d, want Black", i, j, cell.Foreground)
			}
			if cell.Background != White {
				t.Errorf("Lines[%d][%d].Background = %d, want White", i, j, cell.Background)
			}
		}
	}
}

func TestNewPenAndTabs(t *testing.T) {
	s := NewScreen(5, 24)
	if s.Cur != defaultCell() {
		t.Errorf("Cur = %+v, want default cell %+v", s.Cur, defaultCell())
	}
	if len(s.Tabs) != 24 {
		t.Fatalf("len(Tabs) = %d, want 24", len(s.Tabs))
	}
	for c, stop := range s.Tabs {
		want := c%8 == 0
		if stop != want {
			t.Errorf("Tabs[%d] = %v, want %v", c, stop, want)
		}
	}
}

func TestBlankUsesPen(t *testing.T) {
	s := NewScreen(5, 5)
	s.Cur.Foreground = Red
	s.Cur.Background = Blue
	s.Cur.Attributes = int(BoldMask)
	b := s.blank()
	if b.Value != " " {
		t.Errorf("blank Value = %q, want ' '", b.Value)
	}
	if b.Foreground != Red || b.Background != Blue {
		t.Errorf("blank colors = %d/%d, want %d/%d", b.Foreground, b.Background, Red, Blue)
	}
	if b.Attributes != int(BoldMask) {
		t.Errorf("blank Attributes = %d, want %d", b.Attributes, int(BoldMask))
	}
	if !b.Erased {
		t.Errorf("blank cell should be Erased")
	}
}

// TestErasedFlag exercises the lifecycle of Cell.Erased: a fresh screen is all
// erased, writing a glyph clears the flag, and an erase command sets it again
// while keeping the pen's background color.
func TestErasedFlag(t *testing.T) {
	s := NewScreen(2, 5)
	// A fresh screen is entirely erased.
	for r := range s.Lines {
		for c, cell := range s.Lines[r] {
			if !cell.Erased {
				t.Fatalf("fresh cell (%d,%d) not Erased", r, c)
			}
		}
	}
	// Writing a glyph clears Erased on that cell; its neighbor stays erased.
	s.put('X')
	if s.Lines[0][0].Erased {
		t.Errorf("written cell still Erased")
	}
	if !s.Lines[0][1].Erased {
		t.Errorf("untouched neighbor should remain Erased")
	}
	// A written space is NOT erased -- distinguishable from a blank.
	s.put(' ')
	if s.Lines[0][1].Erased {
		t.Errorf("written space should not be Erased")
	}
	// Erasing the line under a colored pen marks cells Erased but keeps the bg.
	s.Cur.Background = Blue
	funcMap[ansi.EL](s, Params{"2"}) // erase whole line
	for c, cell := range s.Lines[0] {
		if !cell.Erased {
			t.Errorf("erased cell (0,%d) not Erased", c)
		}
		if cell.Background != Blue {
			t.Errorf("erased cell (0,%d) bg = %d, want %d (pen kept)", c, cell.Background, Blue)
		}
	}
}

func TestCellHoldsCluster(t *testing.T) {
	// A cell Value is a string, so it can hold a base rune plus a combining
	// mark as one grapheme cluster, and Dump emits the whole cluster.
	s := NewScreen(1, 3)
	cluster := "e" + string(rune(0x0301)) // base e + COMBINING ACUTE ACCENT
	s.Lines[0][0].Value = cluster
	if got := s.Dump()[0]; got != cluster {
		t.Errorf("Dump = %q, want %q", got, cluster)
	}
}

func TestNewSmall(t *testing.T) {
	s := NewScreen(1, 1)
	if s.Rows != 1 || s.Cols != 1 {
		t.Errorf("NewScreen(1,1): Rows=%d Cols=%d, want 1 1", s.Rows, s.Cols)
	}
	if len(s.Lines) != 1 || len(s.Lines[0]) != 1 {
		t.Errorf("NewScreen(1,1): Lines shape wrong")
	}
}

func TestAddAttrNormal(t *testing.T) {
	if got := addAttr(0xFF, NormalAttr); got != 0 {
		t.Errorf("addAttr(0xFF, NormalAttr) = %d, want 0", got)
	}
}

func TestAddAttrSetsbit(t *testing.T) {
	attrs := []uint{BoldAttr, FaintAttr, ItalicAttr, UnderlineAttr,
		SlowBlinkAttr, RapidBlinkAttr, InverseAttr, HiddenAttr,
		StrikethroughAttr, BrightAttr}
	for _, attr := range attrs {
		got := addAttr(0, attr)
		want := uint(1) << (attr - 1)
		if got != want {
			t.Errorf("addAttr(0, %d) = %b, want %b", attr, got, want)
		}
	}
}

func TestAddAttrAccumulates(t *testing.T) {
	bits := addAttr(0, BoldAttr)
	bits = addAttr(bits, ItalicAttr)
	if bits&(1<<(BoldAttr-1)) == 0 {
		t.Error("Bold bit lost after adding Italic")
	}
	if bits&(1<<(ItalicAttr-1)) == 0 {
		t.Error("Italic bit not set")
	}
}

func TestAddAttrIdempotent(t *testing.T) {
	once := addAttr(0, BoldAttr)
	twice := addAttr(once, BoldAttr)
	if once != twice {
		t.Errorf("addAttr idempotent: %b != %b", once, twice)
	}
}

func TestParamsInt(t *testing.T) {
	p := Params{"3", "42", "bad", ""}
	tests := []struct {
		n    int
		want int
	}{
		{0, 3},
		{1, 42},
		{2, 0}, // non-integer returns 0
		{3, 0}, // empty string returns 0
		{-1, 0},
		{4, 0}, // out of range
	}
	for _, tt := range tests {
		if got := p.Int(tt.n); got != tt.want {
			t.Errorf("Params.Int(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

func TestParamsStr(t *testing.T) {
	p := Params{"hello", "world"}
	tests := []struct {
		n    int
		want string
	}{
		{0, "hello"},
		{1, "world"},
		{-1, ""},
		{2, ""},
	}
	for _, tt := range tests {
		if got := p.Str(tt.n); got != tt.want {
			t.Errorf("Params.Str(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestParamsAmt(t *testing.T) {
	p := Params{"3", "0", "bad", ""}
	tests := []struct {
		n    int
		want int
	}{
		{0, 3},  // explicit value
		{1, 1},  // zero defaults to 1
		{2, 1},  // non-integer defaults to 1
		{3, 1},  // empty defaults to 1
		{-1, 1}, // out of range defaults to 1
		{4, 1},  // out of range defaults to 1
	}
	for _, tt := range tests {
		if got := p.Amt(tt.n); got != tt.want {
			t.Errorf("Params.Amt(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

func TestFuncMap(t *testing.T) {
	tests := []struct {
		name               string
		fn                 ansi.Name
		params             Params
		startRow, startCol int
		wantRow, wantCol   int
	}{
		// Backspace moves left, stops at column 0.
		{"BS", ansi.BS, nil, 5, 5, 5, 4},
		{"BS at left edge", ansi.BS, nil, 5, 0, 5, 0},

		// Cursor up decreases the row; default amount is 1.
		{"CUU default", ansi.CUU, nil, 5, 3, 4, 3},
		{"CUU n", ansi.CUU, Params{"3"}, 5, 3, 2, 3},
		{"CUU clamps to top", ansi.CUU, Params{"99"}, 5, 3, 0, 3},

		// Cursor down increases the row; default amount is 1.
		{"CUD default", ansi.CUD, nil, 5, 3, 6, 3},
		{"CUD n", ansi.CUD, Params{"3"}, 5, 3, 8, 3},
		// Row clamps against Rows (10), not Cols (20).
		{"CUD clamps to bottom", ansi.CUD, Params{"99"}, 5, 3, 9, 3},

		// Cursor forward/back move the column.
		{"CUF default", ansi.CUF, nil, 5, 3, 5, 4},
		{"CUF n", ansi.CUF, Params{"4"}, 5, 3, 5, 7},
		{"CUF clamps to right", ansi.CUF, Params{"99"}, 5, 3, 5, 19},
		{"CUB default", ansi.CUB, nil, 5, 3, 5, 2},
		{"CUB clamps to left", ansi.CUB, Params{"99"}, 5, 3, 5, 0},

		// Cursor horizontal absolute is 1-based: column 1 -> index 0.
		{"CHA default", ansi.CHA, nil, 5, 7, 5, 0},
		{"CHA col 1", ansi.CHA, Params{"1"}, 5, 7, 5, 0},
		{"CHA col 5", ansi.CHA, Params{"5"}, 5, 7, 5, 4},
		{"CHA clamps", ansi.CHA, Params{"99"}, 5, 7, 5, 19},

		// Next/previous line move the row and reset the column.
		{"CNL default", ansi.CNL, nil, 5, 7, 6, 0},
		{"CNL n", ansi.CNL, Params{"2"}, 5, 7, 7, 0},
		{"CNL clamps", ansi.CNL, Params{"99"}, 5, 7, 9, 0},
		{"CPL default", ansi.CPL, nil, 5, 7, 4, 0},
		{"CPL clamps", ansi.CPL, Params{"99"}, 5, 7, 0, 0},

		// Carriage return resets the column only.
		{"CR", ansi.CR, nil, 5, 7, 5, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fn, ok := funcMap[tt.fn]
			if !ok {
				t.Fatalf("funcMap has no entry for %v", tt.fn)
			}
			s := NewScreen(10, 20)
			s.Row, s.Col = tt.startRow, tt.startCol
			fn(s, tt.params)
			if s.Row != tt.wantRow || s.Col != tt.wantCol {
				t.Errorf("%s: got Row=%d Col=%d, want Row=%d Col=%d",
					tt.name, s.Row, s.Col, tt.wantRow, tt.wantCol)
			}
		})
	}
}

func TestCursorPositioning(t *testing.T) {
	tests := []struct {
		name             string
		fn               ansi.Name
		params           Params
		wantRow, wantCol int
	}{
		// CUP/HVP are 1-based row;col, default 1;1 -> (0,0).
		{"CUP home (no params)", ansi.CUP, nil, 0, 0},
		{"CUP 1;1", ansi.CUP, Params{"1", "1"}, 0, 0},
		{"CUP 5;10", ansi.CUP, Params{"5", "10"}, 4, 9},
		{"CUP row only", ansi.CUP, Params{"5"}, 4, 0},
		{"CUP clamps", ansi.CUP, Params{"99", "99"}, 9, 19},
		{"HVP 3;4", ansi.HVP, Params{"3", "4"}, 2, 3},
		{"HVP home", ansi.HVP, nil, 0, 0},
		// VPA sets the row only, HPA the column only.
		{"VPA 7", ansi.VPA, Params{"7"}, 6, 5},
		{"VPA default", ansi.VPA, nil, 0, 5},
		{"VPA clamps", ansi.VPA, Params{"99"}, 9, 5},
		{"HPA 7", ansi.HPA, Params{"7"}, 5, 6},
		{"HPA default", ansi.HPA, nil, 5, 0},
		{"HPA clamps", ansi.HPA, Params{"99"}, 5, 19},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScreen(10, 20)
			s.Row, s.Col = 5, 5 // known starting point
			funcMap[tt.fn](s, tt.params)
			if s.Row != tt.wantRow || s.Col != tt.wantCol {
				t.Errorf("%s: got Row=%d Col=%d, want Row=%d Col=%d",
					tt.name, s.Row, s.Col, tt.wantRow, tt.wantCol)
			}
		})
	}
}

func TestCursorRelative(t *testing.T) {
	tests := []struct {
		name             string
		fn               ansi.Name
		params           Params
		wantRow, wantCol int
	}{
		{"HPR default", ansi.HPR, nil, 5, 6},
		{"HPR 3", ansi.HPR, Params{"3"}, 5, 8},
		{"HPR clamps", ansi.HPR, Params{"99"}, 5, 19},
		{"HPB default", ansi.HPB, nil, 5, 4},
		{"HPB clamps", ansi.HPB, Params{"99"}, 5, 0},
		{"VPR default", ansi.VPR, nil, 6, 5},
		{"VPR clamps", ansi.VPR, Params{"99"}, 9, 5},
		{"VPB default", ansi.VPB, nil, 4, 5},
		{"VPB clamps", ansi.VPB, Params{"99"}, 0, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScreen(10, 20)
			s.Row, s.Col = 5, 5
			funcMap[tt.fn](s, tt.params)
			if s.Row != tt.wantRow || s.Col != tt.wantCol {
				t.Errorf("%s: got Row=%d Col=%d, want Row=%d Col=%d",
					tt.name, s.Row, s.Col, tt.wantRow, tt.wantCol)
			}
		})
	}
}

// markScreen sets every cell's Value to a non-blank marker so erase/scroll
// operations can be observed by which cells become blank (space) again.
func markScreen(s *Screen, r rune) {
	for _, line := range s.Lines {
		for c := range line {
			line[c].Value = string(r)
		}
	}
}

// rowPattern renders a row as '.' for blank cells and 'X' for non-blank ones.
func rowPattern(line Line) string {
	b := make([]byte, len(line))
	for i, c := range line {
		if c.Value == " " {
			b[i] = '.'
		} else {
			b[i] = 'X'
		}
	}
	return string(b)
}

func countBlanks(s *Screen) int {
	n := 0
	for _, line := range s.Lines {
		for _, c := range line {
			if c.Value == " " {
				n++
			}
		}
	}
	return n
}

func TestEraseLine(t *testing.T) {
	tests := []struct {
		name    string
		params  Params
		pattern string
	}{
		{"EL default (cursor to end)", nil, "XXXXX..............."},
		{"EL 0", Params{"0"}, "XXXXX..............."},
		{"EL 1 (start to cursor)", Params{"1"}, "......XXXXXXXXXXXXXX"},
		{"EL 2 (whole line)", Params{"2"}, "...................."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScreen(10, 20)
			markScreen(s, 'X')
			s.Row, s.Col = 2, 5
			funcMap[ansi.EL](s, tt.params)
			if got := rowPattern(s.Lines[2]); got != tt.pattern {
				t.Errorf("row 2 = %q, want %q", got, tt.pattern)
			}
			// Other rows must be untouched.
			if got := rowPattern(s.Lines[0]); got != "XXXXXXXXXXXXXXXXXXXX" {
				t.Errorf("row 0 modified: %q", got)
			}
		})
	}
}

func TestEraseChar(t *testing.T) {
	tests := []struct {
		name    string
		params  Params
		pattern string
	}{
		{"ECH default (1)", nil, "XXXXX.XXXXXXXXXXXXXX"},
		{"ECH 3", Params{"3"}, "XXXXX...XXXXXXXXXXXX"},
		{"ECH clamps past edge", Params{"99"}, "XXXXX..............."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScreen(10, 20)
			markScreen(s, 'X')
			s.Row, s.Col = 2, 5
			funcMap[ansi.ECH](s, tt.params)
			if got := rowPattern(s.Lines[2]); got != tt.pattern {
				t.Errorf("row 2 = %q, want %q", got, tt.pattern)
			}
			if s.Row != 2 || s.Col != 5 {
				t.Errorf("cursor moved to %d,%d", s.Row, s.Col)
			}
		})
	}
}

func TestEraseDisplay(t *testing.T) {
	// Cursor at row 2, col 5 on a 10x20 screen.
	t.Run("mode 0 (cursor to end)", func(t *testing.T) {
		s := NewScreen(10, 20)
		markScreen(s, 'X')
		s.Row, s.Col = 2, 5
		funcMap[ansi.ED](s, nil)
		if got := countBlanks(s); got != 155 {
			t.Errorf("blanks = %d, want 155", got)
		}
		if got := rowPattern(s.Lines[2]); got != "XXXXX..............." {
			t.Errorf("row 2 = %q", got)
		}
		if got := rowPattern(s.Lines[1]); got != "XXXXXXXXXXXXXXXXXXXX" {
			t.Errorf("row 1 should be untouched: %q", got)
		}
		if got := rowPattern(s.Lines[3]); got != "...................." {
			t.Errorf("row 3 should be cleared: %q", got)
		}
	})
	t.Run("mode 1 (start to cursor)", func(t *testing.T) {
		s := NewScreen(10, 20)
		markScreen(s, 'X')
		s.Row, s.Col = 2, 5
		funcMap[ansi.ED](s, Params{"1"})
		if got := countBlanks(s); got != 46 {
			t.Errorf("blanks = %d, want 46", got)
		}
		if got := rowPattern(s.Lines[2]); got != "......XXXXXXXXXXXXXX" {
			t.Errorf("row 2 = %q", got)
		}
		if got := rowPattern(s.Lines[3]); got != "XXXXXXXXXXXXXXXXXXXX" {
			t.Errorf("row 3 should be untouched: %q", got)
		}
	})
	t.Run("mode 2 (whole screen)", func(t *testing.T) {
		s := NewScreen(10, 20)
		markScreen(s, 'X')
		s.Row, s.Col = 2, 5
		funcMap[ansi.ED](s, Params{"2"})
		if got := countBlanks(s); got != 200 {
			t.Errorf("blanks = %d, want 200", got)
		}
	})
}

// labelRows sets every cell in row r to the digit rune for r (rows 0-9), so
// scrolling can be tracked by reading any column of a row.
func labelRows(s *Screen) {
	for r, line := range s.Lines {
		for c := range line {
			line[c].Value = string(rune('0' + r))
		}
	}
}

// rowLabel returns the marker rune in column 0 of row r (' ' for a blank row).
func rowLabel(s *Screen, r int) rune {
	v := s.Lines[r][0].Value
	if v == "" {
		return ' '
	}
	return []rune(v)[0]
}

func TestScrollUp(t *testing.T) {
	s := NewScreen(10, 5)
	labelRows(s)
	s.Row, s.Col = 4, 2
	funcMap[ansi.SU](s, Params{"2"})
	// Rows shift up by 2; bottom two rows blank; cursor unchanged.
	for r := 0; r < 8; r++ {
		if got := rowLabel(s, r); got != rune('0'+r+2) {
			t.Errorf("row %d label = %q, want %q", r, got, rune('0'+r+2))
		}
	}
	for r := 8; r < 10; r++ {
		if got := rowLabel(s, r); got != ' ' {
			t.Errorf("row %d label = %q, want blank", r, got)
		}
	}
	if s.Row != 4 || s.Col != 2 {
		t.Errorf("cursor moved to %d,%d", s.Row, s.Col)
	}
}

func TestScrollDown(t *testing.T) {
	s := NewScreen(10, 5)
	labelRows(s)
	funcMap[ansi.SD](s, Params{"2"})
	for r := 0; r < 2; r++ {
		if got := rowLabel(s, r); got != ' ' {
			t.Errorf("row %d label = %q, want blank", r, got)
		}
	}
	for r := 2; r < 10; r++ {
		if got := rowLabel(s, r); got != rune('0'+r-2) {
			t.Errorf("row %d label = %q, want %q", r, got, rune('0'+r-2))
		}
	}
}

func TestNextLine(t *testing.T) {
	t.Run("middle moves down to column 0", func(t *testing.T) {
		s := NewScreen(10, 5)
		labelRows(s)
		s.Row, s.Col = 2, 3
		funcMap[ansi.NEL](s, nil)
		if s.Row != 3 || s.Col != 0 {
			t.Errorf("cursor = %d,%d, want 3,0", s.Row, s.Col)
		}
		if rowLabel(s, 0) != '0' {
			t.Error("contents should not scroll in the middle")
		}
	})
	t.Run("bottom scrolls up", func(t *testing.T) {
		s := NewScreen(10, 5)
		labelRows(s)
		s.Row, s.Col = 9, 3
		funcMap[ansi.NEL](s, nil)
		if s.Row != 9 || s.Col != 0 {
			t.Errorf("cursor = %d,%d, want 9,0", s.Row, s.Col)
		}
		if got := rowLabel(s, 0); got != '1' {
			t.Errorf("row 0 after scroll = %q, want '1'", got)
		}
		if got := rowLabel(s, 9); got != ' ' {
			t.Errorf("row 9 after scroll = %q, want blank", got)
		}
	})
}

func TestLineFeed(t *testing.T) {
	t.Run("middle moves down, column unchanged", func(t *testing.T) {
		s := NewScreen(10, 5)
		labelRows(s)
		s.Row, s.Col = 2, 3
		funcMap[ansi.LF](s, nil)
		if s.Row != 3 || s.Col != 3 {
			t.Errorf("cursor = %d,%d, want 3,3 (column preserved)", s.Row, s.Col)
		}
		if rowLabel(s, 0) != '0' {
			t.Error("contents should not scroll in the middle")
		}
	})
	t.Run("bottom scrolls up, column unchanged", func(t *testing.T) {
		s := NewScreen(10, 5)
		labelRows(s)
		s.Row, s.Col = 9, 3
		funcMap[ansi.LF](s, nil)
		if s.Row != 9 || s.Col != 3 {
			t.Errorf("cursor = %d,%d, want 9,3", s.Row, s.Col)
		}
		if got := rowLabel(s, 0); got != '1' {
			t.Errorf("row 0 after scroll = %q, want '1'", got)
		}
		if got := rowLabel(s, 9); got != ' ' {
			t.Errorf("row 9 after scroll = %q, want blank", got)
		}
	})
}

func TestReverseIndex(t *testing.T) {
	t.Run("middle moves up, column unchanged", func(t *testing.T) {
		s := NewScreen(10, 5)
		labelRows(s)
		s.Row, s.Col = 2, 3
		funcMap[ansi.RI](s, nil)
		if s.Row != 1 || s.Col != 3 {
			t.Errorf("cursor = %d,%d, want 1,3", s.Row, s.Col)
		}
	})
	t.Run("top scrolls down", func(t *testing.T) {
		s := NewScreen(10, 5)
		labelRows(s)
		s.Row, s.Col = 0, 3
		funcMap[ansi.RI](s, nil)
		if s.Row != 0 || s.Col != 3 {
			t.Errorf("cursor = %d,%d, want 0,3", s.Row, s.Col)
		}
		if got := rowLabel(s, 0); got != ' ' {
			t.Errorf("row 0 after scroll = %q, want blank", got)
		}
		if got := rowLabel(s, 1); got != '0' {
			t.Errorf("row 1 after scroll = %q, want '0'", got)
		}
	})
}

func TestInsertLines(t *testing.T) {
	s := NewScreen(10, 5)
	labelRows(s)
	s.Row, s.Col = 3, 4
	funcMap[ansi.IL](s, Params{"2"})
	// Rows 0-2 unchanged; rows 3-4 blank; old rows 3-7 now at 5-9.
	for r := 0; r < 3; r++ {
		if got := rowLabel(s, r); got != rune('0'+r) {
			t.Errorf("row %d label = %q, want %q", r, got, rune('0'+r))
		}
	}
	for r := 3; r < 5; r++ {
		if got := rowLabel(s, r); got != ' ' {
			t.Errorf("row %d label = %q, want blank", r, got)
		}
	}
	for r := 5; r < 10; r++ {
		if got := rowLabel(s, r); got != rune('0'+r-2) {
			t.Errorf("row %d label = %q, want %q", r, got, rune('0'+r-2))
		}
	}
	if s.Col != 0 {
		t.Errorf("Col = %d, want 0 (left margin)", s.Col)
	}
}

func TestDeleteLines(t *testing.T) {
	s := NewScreen(10, 5)
	labelRows(s)
	s.Row, s.Col = 3, 4
	funcMap[ansi.DL](s, Params{"2"})
	// Rows 0-2 unchanged; old rows 5-9 now at 3-7; rows 8-9 blank.
	for r := 0; r < 3; r++ {
		if got := rowLabel(s, r); got != rune('0'+r) {
			t.Errorf("row %d label = %q, want %q", r, got, rune('0'+r))
		}
	}
	for r := 3; r < 8; r++ {
		if got := rowLabel(s, r); got != rune('0'+r+2) {
			t.Errorf("row %d label = %q, want %q", r, got, rune('0'+r+2))
		}
	}
	for r := 8; r < 10; r++ {
		if got := rowLabel(s, r); got != ' ' {
			t.Errorf("row %d label = %q, want blank", r, got)
		}
	}
	if s.Col != 0 {
		t.Errorf("Col = %d, want 0 (left margin)", s.Col)
	}
}

// labelCols sets row r's cells to 'a', 'b', 'c', ... so horizontal shifts can
// be read back as a string.
func labelCols(s *Screen, r int) {
	for c := range s.Lines[r] {
		s.Lines[r][c].Value = string(rune('a' + c))
	}
}

func rowString(line Line) string {
	var out string
	for _, c := range line {
		out += c.Value
	}
	return out
}

func TestInsertChars(t *testing.T) {
	tests := []struct {
		name   string
		params Params
		want   string
	}{
		{"ICH default (1)", nil, "abc defghi"},
		{"ICH 2", Params{"2"}, "abc  defgh"},
		{"ICH clamps to right edge", Params{"99"}, "abc       "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScreen(3, 10)
			labelCols(s, 1)
			s.Row, s.Col = 1, 3
			funcMap[ansi.ICH](s, tt.params)
			if got := rowString(s.Lines[1]); got != tt.want {
				t.Errorf("row = %q, want %q", got, tt.want)
			}
			if s.Row != 1 || s.Col != 3 {
				t.Errorf("cursor moved to %d,%d", s.Row, s.Col)
			}
		})
	}
}

func TestDeleteChars(t *testing.T) {
	tests := []struct {
		name   string
		params Params
		want   string
	}{
		{"DCH default (1)", nil, "abcefghij "},
		{"DCH 2", Params{"2"}, "abcfghij  "},
		{"DCH clamps to right edge", Params{"99"}, "abc       "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScreen(3, 10)
			labelCols(s, 1)
			s.Row, s.Col = 1, 3
			funcMap[ansi.DCH](s, tt.params)
			if got := rowString(s.Lines[1]); got != tt.want {
				t.Errorf("row = %q, want %q", got, tt.want)
			}
			if s.Row != 1 || s.Col != 3 {
				t.Errorf("cursor moved to %d,%d", s.Row, s.Col)
			}
		})
	}
}

func TestTabForward(t *testing.T) {
	// Default stops every 8 columns: 0, 8, 16 on a 20-wide screen.
	tests := []struct {
		start, want int
	}{
		{0, 8},
		{5, 8},
		{8, 16},
		{16, 19}, // no stop past 16: clamp to last column
		{19, 19},
	}
	for _, tt := range tests {
		s := NewScreen(3, 20)
		s.Col = tt.start
		funcMap[ansi.HT](s, nil)
		if s.Col != tt.want {
			t.Errorf("HT from %d -> %d, want %d", tt.start, s.Col, tt.want)
		}
	}
}

func TestTabForwardN(t *testing.T) {
	s := NewScreen(3, 20)
	s.Col = 0
	funcMap[ansi.CHT](s, Params{"2"})
	if s.Col != 16 {
		t.Errorf("CHT 2 from 0 -> %d, want 16", s.Col)
	}
}

func TestTabBackward(t *testing.T) {
	s := NewScreen(3, 20)
	s.Col = 17
	funcMap[ansi.CBT](s, Params{"2"})
	if s.Col != 8 {
		t.Errorf("CBT 2 from 17 -> %d, want 8", s.Col)
	}
	s.Col = 5
	funcMap[ansi.CBT](s, nil)
	if s.Col != 0 {
		t.Errorf("CBT from 5 -> %d, want 0", s.Col)
	}
}

func TestTabSet(t *testing.T) {
	s := NewScreen(3, 20)
	s.Col = 5
	funcMap[ansi.HTS](s, nil)
	s.Col = 0
	funcMap[ansi.HT](s, nil)
	if s.Col != 5 {
		t.Errorf("HT after setting stop at 5 -> %d, want 5", s.Col)
	}
}

func TestTabClear(t *testing.T) {
	t.Run("clear stop at cursor", func(t *testing.T) {
		s := NewScreen(3, 20)
		s.Col = 8
		funcMap[ansi.TBC](s, nil) // clear stop at col 8
		s.Col = 0
		funcMap[ansi.HT](s, nil)
		if s.Col != 16 {
			t.Errorf("HT after clearing stop 8 -> %d, want 16", s.Col)
		}
	})
	t.Run("clear all stops", func(t *testing.T) {
		s := NewScreen(3, 20)
		funcMap[ansi.TBC](s, Params{"3"})
		s.Col = 0
		funcMap[ansi.HT](s, nil)
		if s.Col != 19 {
			t.Errorf("HT after clearing all stops -> %d, want 19", s.Col)
		}
	})
}

func TestSGRAttributes(t *testing.T) {
	s := NewScreen(3, 10)

	funcMap[ansi.SGR](s, Params{"1", "3"}) // bold + italic
	if want := int(BoldMask | ItalicMask); s.Cur.Attributes != want {
		t.Errorf("after 1;3: Attributes = %b, want %b", s.Cur.Attributes, want)
	}

	funcMap[ansi.SGR](s, Params{"4"}) // add underline
	if s.Cur.Attributes&int(UnderlineMask) == 0 {
		t.Error("underline not set")
	}

	funcMap[ansi.SGR](s, Params{"23"}) // clear italic only
	if s.Cur.Attributes&int(ItalicMask) != 0 {
		t.Error("italic not cleared by 23")
	}
	if s.Cur.Attributes&int(BoldMask) == 0 {
		t.Error("bold should survive 23")
	}

	funcMap[ansi.SGR](s, nil) // reset
	if s.Cur != defaultCell() {
		t.Errorf("after reset: Cur = %+v, want default", s.Cur)
	}
}

func TestSGRColors(t *testing.T) {
	tests := []struct {
		name   string
		params Params
		fg, bg int
	}{
		{"basic fg/bg", Params{"31", "42"}, Red, Green},
		{"default fg", Params{"31", "39"}, DefaultForeground, DefaultBackground},
		{"default bg", Params{"42", "49"}, DefaultForeground, DefaultBackground},
		{"bright fg", Params{"91"}, Red + 8, DefaultBackground},
		{"bright bg", Params{"101"}, DefaultForeground, Red + 8},
		{"256 fg", Params{"38", "5", "200"}, 200, DefaultBackground},
		{"256 bg", Params{"48", "5", "123"}, DefaultForeground, 123},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScreen(3, 10)
			funcMap[ansi.SGR](s, tt.params)
			if s.Cur.Foreground != tt.fg || s.Cur.Background != tt.bg {
				t.Errorf("fg/bg = %d/%d, want %d/%d",
					s.Cur.Foreground, s.Cur.Background, tt.fg, tt.bg)
			}
		})
	}
}

func TestSGRTruecolorConsumed(t *testing.T) {
	// 38;2;r;g;b is not representable; it must be skipped without misreading
	// the trailing parameter (here 1 = bold).
	s := NewScreen(3, 10)
	funcMap[ansi.SGR](s, Params{"38", "2", "10", "20", "30", "1"})
	if s.Cur.Foreground != DefaultForeground {
		t.Errorf("truecolor should leave fg unchanged, got %d", s.Cur.Foreground)
	}
	if s.Cur.Attributes&int(BoldMask) == 0 {
		t.Error("trailing bold (1) after truecolor was not applied")
	}
}

func TestSGRAffectsErase(t *testing.T) {
	// The pen set by SGR must be used when erasing.
	s := NewScreen(3, 10)
	funcMap[ansi.SGR](s, Params{"44"}) // background blue
	funcMap[ansi.EL](s, Params{"2"})   // clear the cursor's line
	if got := s.Lines[0][0].Background; got != Blue {
		t.Errorf("erased cell Background = %d, want Blue (%d)", got, Blue)
	}
}

func TestModeDefaults(t *testing.T) {
	s := NewScreen(3, 10)
	if !s.CursorVisible {
		t.Error("CursorVisible should default to true")
	}
	if !s.AutoWrap {
		t.Error("AutoWrap should default to true")
	}
	if s.InsertMode {
		t.Error("InsertMode should default to false")
	}
}

func TestModeParams(t *testing.T) {
	tests := []struct {
		params      Params
		wantModes   []int
		wantPrivate bool
	}{
		{Params{"?25"}, []int{25}, true},
		{Params{"?7;25"}, []int{7, 25}, true},
		{Params{"4"}, []int{4}, false},
		{Params{"?"}, nil, true},
		{nil, nil, false},
	}
	for _, tt := range tests {
		modes, private := modeParams(tt.params)
		if private != tt.wantPrivate {
			t.Errorf("modeParams(%v) private = %v, want %v", tt.params, private, tt.wantPrivate)
		}
		if len(modes) != len(tt.wantModes) {
			t.Errorf("modeParams(%v) modes = %v, want %v", tt.params, modes, tt.wantModes)
			continue
		}
		for i := range modes {
			if modes[i] != tt.wantModes[i] {
				t.Errorf("modeParams(%v) modes = %v, want %v", tt.params, modes, tt.wantModes)
				break
			}
		}
	}
}

func TestSetResetMode(t *testing.T) {
	t.Run("cursor visibility (?25)", func(t *testing.T) {
		s := NewScreen(3, 10)
		funcMap[ansi.RM](s, Params{"?25"})
		if s.CursorVisible {
			t.Error("RM ?25 should hide the cursor")
		}
		funcMap[ansi.SM](s, Params{"?25"})
		if !s.CursorVisible {
			t.Error("SM ?25 should show the cursor")
		}
	})
	t.Run("autowrap (?7)", func(t *testing.T) {
		s := NewScreen(3, 10)
		funcMap[ansi.RM](s, Params{"?7"})
		if s.AutoWrap {
			t.Error("RM ?7 should disable autowrap")
		}
		funcMap[ansi.SM](s, Params{"?7"})
		if !s.AutoWrap {
			t.Error("SM ?7 should enable autowrap")
		}
	})
	t.Run("insert mode (4)", func(t *testing.T) {
		s := NewScreen(3, 10)
		funcMap[ansi.SM](s, Params{"4"})
		if !s.InsertMode {
			t.Error("SM 4 should enable insert mode")
		}
		funcMap[ansi.RM](s, Params{"4"})
		if s.InsertMode {
			t.Error("RM 4 should disable insert mode")
		}
	})
	t.Run("multiple private modes (?7;25)", func(t *testing.T) {
		s := NewScreen(3, 10)
		funcMap[ansi.RM](s, Params{"?7;25"})
		if s.AutoWrap || s.CursorVisible {
			t.Errorf("RM ?7;25 should clear both: AutoWrap=%v CursorVisible=%v",
				s.AutoWrap, s.CursorVisible)
		}
	})
	t.Run("ANSI mode number is not a private mode", func(t *testing.T) {
		// "4" (IRM) must not be confused with private mode 4.
		s := NewScreen(3, 10)
		funcMap[ansi.SM](s, Params{"4"})
		if !s.InsertMode {
			t.Error("SM 4 should set IRM")
		}
		if !s.CursorVisible || !s.AutoWrap {
			t.Error("SM 4 should not touch private modes")
		}
	})
	t.Run("unknown mode is ignored", func(t *testing.T) {
		s := NewScreen(3, 10)
		funcMap[ansi.SM](s, Params{"?2004"}) // bracketed paste, unsupported
		if !s.CursorVisible || !s.AutoWrap || s.InsertMode {
			t.Error("unknown mode should leave all flags at defaults")
		}
	})
}

func TestClampRow(t *testing.T) {
	s := NewScreen(10, 20)
	tests := []struct {
		n    int
		want int
	}{
		{0, 0},
		{5, 5},
		{9, 9},
		{10, 9}, // >= Rows clamps to Rows-1
		{100, 9},
		{-1, 0},
		{-99, 0},
	}
	for _, tt := range tests {
		if got := s.ClampRow(tt.n); got != tt.want {
			t.Errorf("ClampRow(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

func TestClampCol(t *testing.T) {
	s := NewScreen(10, 20)
	tests := []struct {
		n    int
		want int
	}{
		{0, 0},
		{10, 10},
		{19, 19},
		{20, 19}, // >= Cols clamps to Cols-1
		{100, 19},
		{-1, 0},
		{-99, 0},
	}
	for _, tt := range tests {
		if got := s.ClampCol(tt.n); got != tt.want {
			t.Errorf("ClampCol(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

// Lines scroll, and are inserted and deleted, only inside the region that
// DECSTBM sets.
func TestScrollRegion(t *testing.T) {
	const page = "\x1b[r\x1b[2J\x1b[1;1Ha\r\nb\r\nc\r\nd\r\ne"
	cases := []struct {
		name, in, want string
		row            int // of the cursor afterwards
	}{
		{"set homes the cursor", "\x1b[2;4r", "abcde", 0},
		{"line feed at the bottom", "\x1b[2;4r\x1b[4;1H\n", "acd e", 3},
		{"line feed above the region", "\x1b[2;4r\n", "abcde", 1},
		{"line feed below the region", "\x1b[2;4r\x1b[5;1H\n", "abcde", 4},
		{"reverse index at the top", "\x1b[2;4r\x1b[2;1H\x1bM", "a bce", 1},
		{"reverse index above the region", "\x1b[2;4r\x1bM", "abcde", 0},
		{"scroll up", "\x1b[2;4r\x1b[2S", "ad  e", 0},
		{"scroll down", "\x1b[2;4r\x1b[1T", "a bce", 0},
		{"delete lines", "\x1b[2;4r\x1b[3;1H\x1b[1M", "abd e", 2},
		{"insert lines", "\x1b[2;4r\x1b[3;1H\x1b[1L", "ab ce", 2},
		{"insert more lines than fit", "\x1b[2;4r\x1b[3;1H\x1b[9L", "ab  e", 2},
		{"insert outside", "\x1b[2;4r\x1b[1L", "abcde", 0},
		{"reset", "\x1b[2;4r\x1b[r\x1b[1M", "bcde ", 0},
		{"one row is no region", "\x1b[2;4r\x1b[3;3r\x1b[1S", "acd e", 0},
	}
	for _, c := range cases {
		tm := New(5, 10)
		if _, err := tm.Write([]byte(page + c.in)); err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, l := range tm.Current.Lines {
			got += l[0].Value
		}
		if got != c.want || tm.Current.Row != c.row {
			t.Errorf("%s: rows %q, cursor on row %d; want %q, row %d", c.name, got, tm.Current.Row, c.want, c.row)
		}
	}
}
