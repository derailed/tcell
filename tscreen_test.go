// Copyright 2026 The TCell Authors
//
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package tcell

import "testing"

// engage resizes the cell buffer to the terminal it comes back to, because the
// pane can be a different size than it was when the program was suspended.
// draw walks the buffer with t.w and t.h, so the three have to agree: a buffer
// narrower than t.w leaves drawCell past the edge, where GetContent reports a
// width of 0 and draw adds width-1, stepping back onto the same cell forever.
func TestFitScreenKeepsTheDrawAreaInsideTheBuffer(t *testing.T) {
	tests := []struct {
		name          string
		before, after [2]int
	}{
		{"shrank while suspended", [2]int{245, 40}, [2]int{244, 40}},
		{"grew while suspended", [2]int{244, 40}, [2]int{245, 41}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var cells CellBuffer
			cells.Resize(test.before[0], test.before[1])
			s := &tScreen{cells: cells}
			s.w, s.h = test.before[0], test.before[1]

			s.fitScreen(test.after[0], test.after[1])

			if s.w != test.after[0] || s.h != test.after[1] {
				t.Fatalf("screen size = %dx%d, want %dx%d", s.w, s.h, test.after[0], test.after[1])
			}
			if w, h := s.cells.Size(); w != s.w || h != s.h {
				t.Fatalf("cells = %dx%d, draw area = %dx%d", w, h, s.w, s.h)
			}
		})
	}
}
