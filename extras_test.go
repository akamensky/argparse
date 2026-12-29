package argparse

import (
	"strings"
	"testing"
)

func TestUsageMultilineHelp(t *testing.T) {
	p := NewParser("read", "Read input")
	p.String("", "input", &Options{Help: "Possible values:\nnot set - read from stdin\ngs://bucket - read from GCS"})

	want := "      --input  Possible values:\n" +
		"               not set - read from stdin\n" +
		"               gs://bucket - read from GCS\n"
	if got := p.Usage(nil); !strings.Contains(got, want) {
		t.Errorf("usage:\n%s\nwant help block:\n%s", got, want)
	}
}

func TestAddToLastLineMultiline(t *testing.T) {
	for _, tt := range []struct{ help, want string }{
		{"one\ntwo three four", "flag one\n     two three\n     four"},
		{"one two three\nfour", "flag one two\n     three\n     four"},
		{"one\n\ntwo\n", "flag one\n\n     two\n"},
		{"one\nlonger-than-the-column", "flag one\n     longer-than-the-column"},
	} {
		if got := addToLastLine("flag", tt.help, 15, 4, true); got != tt.want {
			t.Errorf("help %q: got %q, want %q", tt.help, got, tt.want)
		}
	}
}
