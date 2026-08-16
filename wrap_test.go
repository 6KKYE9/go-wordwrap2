package wordwrap

import (
	"strings"
	"testing"
)

func TestWrap(t *testing.T) {
	// 普通按词换行
	got := Wrap("the quick brown fox", 10)
	want := []string{"the quick", "brown fox"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("Wrap=%v want %v", got, want)
	}
	// 长词硬断
	got = Wrap("supercalifragilisticexpialidocious", 8)
	if len(got) < 2 {
		t.Errorf("long word not split: %v", got)
	}
	for _, l := range got {
		if displayLen(l) > 8 {
			t.Errorf("line over width: %q", l)
		}
	}
	// 空行保留
	got = Wrap("a\n\nb", 10)
	if strings.Join(got, "|") != "a||b" {
		t.Errorf("blank line: %v", got)
	}
}
