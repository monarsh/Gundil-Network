package logbuf

import (
	"fmt"
	"testing"
)

func TestBuffer(t *testing.T) {
	b := &buffer{}
	fmt.Fprint(b, "a\nb")
	fmt.Fprint(b, "c\n")
	if len(b.lines) != 2 || b.lines[0] != "a" || b.lines[1] != "bc" {
		t.Fatalf("lines = %q", b.lines)
	}
	for i := 0; i < maxLines+10; i++ {
		fmt.Fprintf(b, "%d\n", i)
	}
	if len(b.lines) != maxLines || b.lines[maxLines-1] != fmt.Sprint(maxLines+9) {
		t.Fatalf("len = %d last = %q", len(b.lines), b.lines[len(b.lines)-1])
	}
}
