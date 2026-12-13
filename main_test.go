package main

import "testing"

func TestWindowSizeUsesWorkAreaRatio(t *testing.T) {
	cases := []struct {
		w, h         float32
		wantW, wantH int
	}{
		{1920, 1040, 1728, 936},
		{1366, 728, 1229, 655},
		{3840, 2080, 3456, 1872},
		{1568, 980, 1411, 882},
		{600, 380, 600, 380},
	}
	for _, c := range cases {
		gotW, gotH := windowSize(c.w, c.h)
		if gotW != c.wantW || gotH != c.wantH {
			t.Errorf("windowSize(%v,%v) = %dx%d, want %dx%d", c.w, c.h, gotW, gotH, c.wantW, c.wantH)
		}
	}
}
