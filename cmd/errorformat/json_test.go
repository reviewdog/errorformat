package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/reviewdog/errorformat"
	"github.com/reviewdog/errorformat/writer"
)

func TestRunJSONFormats(t *testing.T) {
	for _, in := range []string{"", "a.go:1: first", "a.go:1: first\nb.go:2: second"} {
		var array, lines bytes.Buffer
		for _, tc := range []struct {
			format string
			out    io.Writer
		}{{"json", &array}, {"jsonl", &lines}} {
			if err := run(strings.NewReader(in), tc.out, []string{"%f:%l: %m"}, option{writerFmt: tc.format}, writer.SarifOption{}); err != nil {
				t.Fatalf("%s: %v", tc.format, err)
			}
		}
		if in == "" && (array.String() != "[]\n" || lines.Len() != 0) {
			t.Fatalf("empty input: json=%q jsonl=%q", array.String(), lines.String())
		}
		var got []errorformat.Entry
		if err := json.Unmarshal(array.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		want := []errorformat.Entry{}
		for _, line := range strings.Split(strings.TrimSpace(lines.String()), "\n") {
			if line == "" {
				continue
			}
			var entry errorformat.Entry
			if err := json.Unmarshal([]byte(line), &entry); err != nil {
				t.Fatal(err)
			}
			want = append(want, entry)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("array=%+v; JSON Lines=%+v", got, want)
		}
	}
}

type rejectSuffix struct{ err error }

func (w rejectSuffix) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("]\n")) {
		return 0, w.err
	}
	return len(p), nil
}

func TestRunJSONReturnsFinalWriteError(t *testing.T) {
	want := errors.New("cannot write report")
	for _, in := range []string{"", "a.go:1: first"} {
		err := run(strings.NewReader(in), rejectSuffix{want}, []string{"%f:%l: %m"}, option{writerFmt: "json"}, writer.SarifOption{})
		if err != want {
			t.Errorf("input %q: got %v; want %v", in, err, want)
		}
	}
}

func TestRunReturnsScanError(t *testing.T) {
	in := "a.go:1: first\nb.go:2: " + strings.Repeat("x", bufio.MaxScanTokenSize) + "\nc.go:3: last"
	for _, format := range []string{"template", "checkstyle", "json", "jsonl", "sarif"} {
		t.Run(format, func(t *testing.T) {
			var out bytes.Buffer
			opt := option{entryFmt: "{{.String}}", writerFmt: format}
			err := run(strings.NewReader(in), &out, []string{"%f:%l: %m"}, opt, writer.SarifOption{ToolName: "test"})
			if !errors.Is(err, bufio.ErrTooLong) {
				t.Errorf("got error %v; want %v", err, bufio.ErrTooLong)
			}
			switch format {
			case "json":
				// The array must stay open so that it is not mistaken for a complete report.
				if !strings.HasPrefix(out.String(), "[{") || json.Valid(out.Bytes()) {
					t.Errorf("want an unterminated array, got %q", out.String())
				}
			case "checkstyle", "sarif":
				if out.Len() != 0 {
					t.Errorf("want no output, got %q", out.String())
				}
			default:
				if !strings.Contains(out.String(), "a.go") {
					t.Errorf("entry before the long line is missing: %q", out.String())
				}
			}
		})
	}
}
