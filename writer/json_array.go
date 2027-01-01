package writer

import (
	"encoding/json"
	"io"

	"github.com/reviewdog/errorformat"
)

// JSONArray writes one JSON array, encoding entries as they arrive.
type JSONArray struct {
	w        io.Writer
	started  bool
	finished bool
}

// NewJSONArray creates an array writer. Call Flush after writing the last entry,
// including when the report is empty.
func NewJSONArray(w io.Writer) *JSONArray {
	return &JSONArray{w: w}
}

func (j *JSONArray) Write(e *errorformat.Entry) error {
	if j.finished {
		return io.ErrClosedPipe
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	prefix := "["
	if j.started {
		prefix = ",\n"
	}
	if _, err := io.WriteString(j.w, prefix); err != nil {
		return err
	}
	if _, err := j.w.Write(b); err != nil {
		return err
	}
	j.started = true
	return nil
}

// Flush completes the document without closing the underlying writer.
func (j *JSONArray) Flush() error {
	if j.finished {
		return nil
	}
	suffix := "]\n"
	if !j.started {
		suffix = "[]\n"
	}
	_, err := io.WriteString(j.w, suffix)
	if err == nil {
		j.finished = true
	}
	return err
}
