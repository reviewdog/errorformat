package writer

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"testing"

	"github.com/reviewdog/errorformat"
)

func TestJSONArray(t *testing.T) {
	entries := []*errorformat.Entry{
		{Filename: "a.go", Lnum: 5, Text: "two\nlines", Lines: []string{"first", "second"}},
		{Filename: "b.go", Lnum: 11, Text: "a quoted \"word\" and π", Valid: true},
	}
	var out bytes.Buffer
	w := NewJSONArray(&out)
	for _, e := range entries {
		if err := w.Write(e); err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(out.Bytes(), []byte(e.Filename)) {
			t.Fatalf("entry not written before flush: %s", out.String())
		}
	}
	for i := 0; i < 2; i++ {
		if err := w.Flush(); err != nil {
			t.Fatal(err)
		}
	}
	var got []*errorformat.Entry
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, entries) {
		t.Errorf("decoded entries: %+v, want %+v", got, entries)
	}
	if err := w.Write(entries[0]); err != io.ErrClosedPipe {
		t.Errorf("write after flush: got %v, want %v", err, io.ErrClosedPipe)
	}
}
