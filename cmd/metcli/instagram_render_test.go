package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/steipete/metcli/internal/inline"
	"github.com/steipete/metcli/internal/instagram"
)

func TestCompactWhitespace(t *testing.T) {
	input := "hello \n  world\t\tfoo"
	if got := compactWhitespace(input); got != "hello world foo" {
		t.Fatalf("unexpected compactWhitespace: %q", got)
	}
	if got := compactWhitespace("   "); got != "" {
		t.Fatalf("expected empty for whitespace-only, got %q", got)
	}
}

func TestRenderItemTextStripsTerminalControls(t *testing.T) {
	var buf bytes.Buffer
	writer := bufio.NewWriter(&buf)
	renderItemText(writer, instagram.MediaItem{
		Username: "ann\x1b[31m",
		Caption:  "hello\x1b[0m world\u009b",
	})
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if strings.ContainsRune(got, '\x1b') || strings.ContainsRune(got, '\u009b') {
		t.Fatalf("control bytes leaked: %q", got)
	}
	if !strings.Contains(got, "@ann") || !strings.Contains(got, "hello") || !strings.Contains(got, "world") {
		t.Fatalf("visible text missing: %q", got)
	}
}

func TestInlineName(t *testing.T) {
	if got := instagram.InlineName(""); got != "instagram.img" {
		t.Fatalf("expected default name, got %q", got)
	}
	if got := instagram.InlineName("abc"); got != "abc.img" {
		t.Fatalf("expected abc.img, got %q", got)
	}
	if got := instagram.InlineName("foo/bar"); got != "bar.img" {
		t.Fatalf("expected bar.img, got %q", got)
	}
}

func TestEstimateRows(t *testing.T) {
	rows := inline.EstimateRows(10, 100, 200, 0.5)
	if rows != 10 {
		t.Fatalf("expected 10 rows, got %d", rows)
	}
	if rows := inline.EstimateRows(0, 100, 200, 0.5); rows != 0 {
		t.Fatalf("expected 0 rows for invalid input, got %d", rows)
	}
}

func TestFormatFlags(t *testing.T) {
	for _, tc := range []struct {
		flags FormatFlags
		raw   string
		want  string
	}{
		{FormatFlags{}, " Inline ", "inline"},
		{FormatFlags{Inline: true, URL: true}, "json", "url"},
		{FormatFlags{Inline: true, URL: true, JSON: true}, "url", "json"},
	} {
		if got, err := tc.flags.resolveFormat(tc.raw, false); err != nil || got != tc.want {
			t.Errorf("%+v: got %q, %v, want %q", tc.flags, got, err, tc.want)
		}
	}
	t.Setenv("METCLI_INLINE", "off")
	if got, err := (FormatFlags{}).resolveFormat("auto", true); got != "url" || err != nil {
		t.Fatalf("profile auto: %q, %v", got, err)
	}
	if _, err := (FormatFlags{}).resolveFormat("auto", false); err == nil {
		t.Fatal("feed accepted auto")
	}
}

func TestHomeFeedWriteFailureAfterPartialOutput(t *testing.T) {
	reader, out := io.Pipe()
	reader.Close()
	defer out.Close()
	writer := bufio.NewWriter(out)
	writer.WriteString("second URL\n")
	flushErr := writer.Flush()
	if err := finishHomeFeed(writer, 1, flushErr); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("reported %v after losing output, want closed pipe", err)
	}
}
