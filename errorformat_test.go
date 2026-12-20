package errorformat

import (
	"bufio"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestScanner_Scan(t *testing.T) {
	defer func(save func(string) bool) { fileexists = save }(fileexists)
	fileexists = func(string) bool { return true }

	tests := []struct {
		efm  []string
		in   string
		want []string
	}{
		{
			efm: []string{`%f:%l:%c: %m`, `%-G%.%#`},
			in: `
golint.new.go:3:5: exported var V should have comment or be unexported
golint.new.go:5:5: exported var NewError1 should have comment or be unexported
golint.new.go:7:1: comment on exported function F should be of the form "F ..."
golint.new.go:11:1: comment on exported function F2 should be of the form "F2 ..."
hoge
		`,
			want: []string{
				`golint.new.go|3 col 5| exported var V should have comment or be unexported`,
				`golint.new.go|5 col 5| exported var NewError1 should have comment or be unexported`,
				`golint.new.go|7 col 1| comment on exported function F should be of the form "F ..."`,
				`golint.new.go|11 col 1| comment on exported function F2 should be of the form "F2 ..."`,
			},
		},
		{
			efm: []string{
				`%C %.%#`,
				`%A  File "%f", line %l%.%#`,
				`%Z%\b%m`,
			},
			in: `
==============================================================
FAIL: testGetTypeIdCachesResult (dbfacadeTest.DjsDBFacadeTest)
--------------------------------------------------------------
Traceback (most recent call last):
  File "unittests/dbfacadeTest.py", line 89, in testFoo
    self.assertEquals(34, dtid)
  File "/usr/lib/python2.2/unittest.py", line 286, in
 failUnlessEqual
    raise self.failureException, \
AssertionError: 34 != 33

--------------------------------------------------------------
Ran 27 tests in 0.063s`,
			want: []string{
				`||`,
				`|| ==============================================================`,
				`|| FAIL: testGetTypeIdCachesResult (dbfacadeTest.DjsDBFacadeTest)`,
				`|| --------------------------------------------------------------`,
				`|| Traceback (most recent call last):`,
				`unittests/dbfacadeTest.py|89| AssertionError: 34 != 33`,
				`||`,
				`|| --------------------------------------------------------------`,
				`|| Ran 27 tests in 0.063s`,
			},
		},
		{
			efm: []string{
				`%A[%f]`,
				`%C%trror`,
				`%C%l,%c`,
				`%Z%m`,
			},
			in: `[~/.vimrc]
Error
12,5`,
			want: []string{"~/.vimrc|12 col 5 error|"},
		},
		{
			efm: []string{
				`%A[%f]`,
				`%C%tarning %n`,
				`%C%l,%c`,
				`%Z%m`,
			},
			in: `[~/.vimrc]
warning 14
12,5`,
			want: []string{"~/.vimrc|12 col 5 warning 14|"},
		},
		{
			efm: []string{
				`$%m`,
				`%-G%.%#`,
			},
			in: `$hoge
$foo
piyo`,
			want: []string{"|| hoge", "|| foo"},
		},
		{
			efm: []string{`(%l,%c): %m`},
			in: `(1,2): abc
(13,27): xyz
hoge`,
			want: []string{"|1 col 2| abc", "|13 col 27| xyz", "|| hoge"},
		},
		{
			efm: []string{`%[a-i]%m`},
			in: `hoge
foo
piyo`,
			want: []string{"|| oge", "|| oo", "|| piyo"},
		},
		{efm: []string{`{%l} %m`}, in: `{14} msg`, want: []string{"|14| msg"}},
		{efm: []string{`[%l] %m`}, in: `[14] msg`, want: []string{"|14| msg"}},
		{
			efm: []string{`%EError %n`, `%Cline %l`, `%Ccolumn %c`, `%Z%m`},
			in: `Error 275
line 42
column 3
' ' expected after '--'`,
			want: []string{"|42 col 3 error 275| ' ' expected after '--'"},
		},
		{ // :h errorformat-separate-filename
			efm: []string{`%+P[%f]`, `(%l,%c)%*[ ]%t%*[^:]: %m`, `%-Q`},
			in: `[a1.tt]
(1,17)  error: ';' missing
(21,2)  warning: variable 'z' not defined
(67,3)  error: end of file found before string ended

[a2.tt]

[a3.tt]
NEW compiler v1.1
(2,2)   warning: variable 'x' not defined
(67,3)  warning: 's' already defined
`,
			want: []string{
				"a1.tt|| [a1.tt]",
				"a1.tt|1 col 17 error| ';' missing",
				"a1.tt|21 col 2 warning| variable 'z' not defined",
				"a1.tt|67 col 3 error| end of file found before string ended",
				"a2.tt|| [a2.tt]",
				"a3.tt|| [a3.tt]",
				"a3.tt|| NEW compiler v1.1",
				"a3.tt|2 col 2 warning| variable 'x' not defined",
				"a3.tt|67 col 3 warning| 's' already defined",
			},
		},
		{
			efm: []string{`%-P[%f]`, `(%l,%c)%*[ ]%t%*[^:]: %m`, `%-Q`, `%-G%.%#`},
			in: `[a1.tt]
(1,17)  error: ';' missing
(21,2)  warning: variable 'z' not defined
(67,3)  error: end of file found before string ended

[a2.tt]

[a3.tt]
NEW compiler v1.1
(2,2)   warning: variable 'x' not defined
(67,3)  warning: 's' already defined
`,
			want: []string{
				"a1.tt|1 col 17 error| ';' missing",
				"a1.tt|21 col 2 warning| variable 'z' not defined",
				"a1.tt|67 col 3 error| end of file found before string ended",
				"a3.tt|2 col 2 warning| variable 'x' not defined",
				"a3.tt|67 col 3 warning| 's' already defined",
			},
		},
		{ // grep format. (ag, pt, etc...)
			efm: []string{`%l:%m`, `%-P%f`, `%-Q`},
			in: `errorformat.go
1:// Package errorformat provides 'errorformat' functionality of Vim. :h
398:// NewEfm converts a 'errorformat' string to regular expression pattern with

README.md
1:## go-errorformat - vim 'errorformat' implementation in Go
`,
			want: []string{
				"errorformat.go|1| // Package errorformat provides 'errorformat' functionality of Vim. :h",
				"errorformat.go|398| // NewEfm converts a 'errorformat' string to regular expression pattern with",
				"README.md|1| ## go-errorformat - vim 'errorformat' implementation in Go",
			},
		},
		{ // sbt
			efm: []string{
				`%E[%t%.%+] %f:%l: error: %m`,
				`%A[%t%.%+] %f:%l: %m`,
				`%Z[%.%+] %p^`,
				`%C[%.%+] %.%#`,
				`%-G%.%#`,
			},
			in: `
[error] /path/to/file:14: error: value ++ is not a member of Int
[error]   val x = 1 ++ 2
[error]             ^
[warn] /path/to/file2:14: local val in method watch is never used
[warn]    val x = 1
[warn]        ^
`,
			want: []string{
				"/path/to/file|14 col 13 error| value ++ is not a member of Int",
				"/path/to/file2|14 col 8 warning| local val in method watch is never used",
			},
		},
		{ // multiline
			efm: []string{
				`%E[%t%.%+] %f:%l: error: %m`,
				`%A[%t%.%+] %f:%l: %m`,
				`[%t%.%+] %f: error: %m`, // oneline
				`%Z[%.%+] %p^`,
				`%C[%.%+] %.%#`,
				`%-G%.%#`,
			},
			in: `
[error] /path/to/file:14: error: value ++ is not a member of Int
[error]   val x = 1 ++ 2
[error]             ^
[error] /path/to/file: error: oneline error for the file
[error] /path/to/file:14: error: multiline
[error]  without pointer
[error] /path/to/file: error: oneline error for the file 2
`,
			want: []string{
				"/path/to/file|14 col 13 error| value ++ is not a member of Int",
				"/path/to/file| error| oneline error for the file",
				"/path/to/file|14 error| multiline",
				"/path/to/file| error| oneline error for the file 2",
			},
		},
		{
			efm: []string{
				`%EMultilineError`,
				`%Z%f:%l-%e:%c-%k`,
			},
			in: `MultilineError
~/.vimrc:1-2:3-4`,
			want: []string{"~/.vimrc|1-2 col 3-4 error|"},
		},
		{ // note
			efm: []string{
				`[%tote]%f:%l:%c: %m`,
				`%-G%.%#`,
			},
			in: `
[note]/path/to/file:1:2: note msg 1
[Note]/path/to/file:1:2: note msg 2`,
			want: []string{
				"/path/to/file|1 col 2 note| note msg 1",
				"/path/to/file|1 col 2 note| note msg 2",
			},
		},
		{ // end line/column
			efm: []string{
				`%f:%l-%e:%c-%k: %m`,
				`%-G%.%#`,
			},
			in: `/path/to/file:1-2:3-4: msg`,
			want: []string{
				"/path/to/file|1-2 col 3-4| msg",
			},
		},
	}
nexttext:
	for _, tt := range tests {
		efm, err := NewErrorformat(tt.efm)
		if err != nil {
			t.Error(err)
			continue
		}
		s := efm.NewScanner(strings.NewReader(tt.in))
		i := 0
		for s.Scan() {
			got := s.Entry().String()
			efm := strings.Join(tt.efm, ",")
			if i >= len(tt.want) {
				t.Errorf("%v:%d: got %q, want is not specified", efm, i, got)
				continue nexttext
			}
			want := tt.want[i]
			if got != want {
				t.Errorf("%v:%d:\ngot:  %q\nwant: %q", efm, i, got, want)
			}
			i++
		}
		if err := s.Err(); err != nil {
			t.Errorf("%v: unexpected error: %v", strings.Join(tt.efm, ","), err)
		}
	}
}

// longLineInput returns an input whose second line is longer than
// bufio.MaxScanTokenSize.
func longLineInput(msgLen int) string {
	return "a.go:1:2: short\n" +
		"b.go:3:4: " + strings.Repeat("x", msgLen) + "\n" +
		"c.go:5:6: after\n"
}

func TestScanner_Err_TooLong(t *testing.T) {
	defer func(save func(string) bool) { fileexists = save }(fileexists)
	fileexists = func(string) bool { return true }

	efm, err := NewErrorformat([]string{`%f:%l:%c: %m`})
	if err != nil {
		t.Fatal(err)
	}
	s := efm.NewScanner(strings.NewReader(longLineInput(bufio.MaxScanTokenSize)))
	var got []string
	for s.Scan() {
		got = append(got, s.Entry().Filename)
	}
	if want := []string{"a.go"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got entries %v, want %v", got, want)
	}
	if err := s.Err(); !errors.Is(err, bufio.ErrTooLong) {
		t.Errorf("Err() = %v, want %v", err, bufio.ErrTooLong)
	}
}

func TestScanner_Buffer(t *testing.T) {
	defer func(save func(string) bool) { fileexists = save }(fileexists)
	fileexists = func(string) bool { return true }

	efm, err := NewErrorformat([]string{`%f:%l:%c: %m`})
	if err != nil {
		t.Fatal(err)
	}
	msgLen := bufio.MaxScanTokenSize
	s := efm.NewScanner(strings.NewReader(longLineInput(msgLen)))
	s.Buffer(nil, 1024*1024)
	var got []*Entry
	for s.Scan() {
		got = append(got, s.Entry())
	}
	if err := s.Err(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d entries, want 3", len(got))
	}
	for i, want := range []string{"a.go", "b.go", "c.go"} {
		if got[i].Filename != want {
			t.Errorf("entry %d: got filename %q, want %q", i, got[i].Filename, want)
		}
	}
	if e := got[1]; e.Lnum != 3 || e.Col != 4 || len(e.Text) != msgLen {
		t.Errorf("long entry: got lnum=%d col=%d len(text)=%d, want lnum=3 col=4 len(text)=%d",
			e.Lnum, e.Col, len(e.Text), msgLen)
	}
}

func TestScanner_Buffer_PanicsAfterScan(t *testing.T) {
	efm, err := NewErrorformat([]string{`%f:%l:%c: %m`})
	if err != nil {
		t.Fatal(err)
	}
	s := efm.NewScanner(strings.NewReader("a.go:1:2: msg\n"))
	s.Scan()
	defer func() {
		if recover() == nil {
			t.Error("Buffer did not panic after Scan")
		}
	}()
	s.Buffer(nil, 1024*1024)
}

func TestScannerMultilineNotes(t *testing.T) {
	efm, err := NewErrorformat([]string{
		`%N%f:%l:%c: note: %m`, `%-Nskip: %m`, `%+Nkeep: %m`,
		`%C  %m`, `%Zend %m`, `%E%f:%l:%c: error: %m`, `%f:%l: %m`,
	})
	if err != nil {
		t.Fatal(err)
	}

	s := efm.NewScanner(strings.NewReader(`skip: ignored
  hidden
end hidden
foo.py:7:2: note: αβ
  more
end final
keep: whole line
  details
skip: ignored after a note
end hidden
bar.py:8: ordinary
bar.py:10:3: error: danger`))
	var got []string
	for s.Scan() {
		got = append(got, s.Entry().String())
	}
	want := []string{
		"foo.py|7 col 2 note| αβ\nmore\nfinal",
		"| note| keep: whole line\ndetails",
		"bar.py|8| ordinary",
		"bar.py|10 col 3 error| danger",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestScannerNoteBeforeUnmatchedLine(t *testing.T) {
	efm, err := NewErrorformat([]string{`%Nnote: %m`, `%C  %m`})
	if err != nil {
		t.Fatal(err)
	}
	s := efm.NewScanner(strings.NewReader("note: message\n  detail\nother\n"))
	if !s.Scan() || s.Entry().Type != 'N' || s.Entry().Text != "message\ndetail" {
		t.Fatalf("expected the note, got %#v", s.Entry())
	}
	if !s.Scan() || s.Entry().Valid || s.Entry().Text != "other" {
		t.Fatalf("expected the unmatched line, got %#v", s.Entry())
	}
	if s.Scan() {
		t.Fatalf("unexpected entry: %#v", s.Entry())
	}
}

func TestEntry_Types(t *testing.T) {
	tests := []struct {
		t    rune
		nr   int
		want string
	}{
		{t: 'e', want: "error"},
		{t: 'E', want: "error"},
		{t: 'e', nr: 14, want: "error 14"},
		{t: 'w', nr: 14, want: "warning 14"},
		{t: 'i', want: "info"},
		{t: 'n', want: "note"},
		{nr: 14, want: "error 14"},
	}
	for _, tt := range tests {
		e := &Entry{Type: tt.t, Nr: tt.nr}
		if got := e.Types(); got != tt.want {
			t.Errorf("(%v, %v): got %q, want %q", e.Type, e.Nr, got, tt.want)
		}
	}
}

type matchCase struct {
	in   string
	want *Match
}

func TestNewEfm(t *testing.T) {
	tests := []struct {
		errorformat string
		cases       []matchCase
	}{
		{
			errorformat: `%f:%l:%c: %m`,
			cases: []matchCase{
				{
					in: "golint.new.go:3:5: exported var V should have comment or be unexported",
					want: &Match{
						F: "golint.new.go",
						L: 3,
						C: 5,
						M: "exported var V should have comment or be unexported",
					},
				},
				{in: "", want: nil},
				{in: "golint.new.go:3:5", want: nil},
				{
					in:   `/path/t\ o/file:1:4: message`,
					want: &Match{F: `/path/t\ o/file`, L: 1, C: 4, M: "message"},
				},
				{
					in:   `\path\to\file:1:4: message`,
					want: &Match{F: `\path\to\file`, L: 1, C: 4, M: "message"},
				},
			},
		},
		{
			errorformat: ``,
			cases: []matchCase{
				{in: "", want: &Match{}},
				{in: "golint.new.go:3:5", want: nil},
			},
		},
		{
			errorformat: `%m %%`,
			cases: []matchCase{
				{in: "50 %", want: &Match{M: "50"}},
				{in: "50 %%", want: nil},
			},
		},
		{
			errorformat: `%*\s%l:%m%*[.!]`,
			cases: []matchCase{
				{in: " \t5:warning!", want: &Match{L: 5, M: "warning"}},
				{in: "5:warning!", want: nil},
			},
		},
		{
			// windows
			errorformat: `%f:%m`,
			cases: []matchCase{
				{
					in:   "c:/foo/bar.c:msg:hi:14",
					want: &Match{F: "c:/foo/bar.c", M: "msg:hi:14"},
				},
				{
					in:   "hoge/c:/foo/bar.c:msg:hi:14",
					want: &Match{F: "hoge/c", M: "/foo/bar.c:msg:hi:14"},
				},
			},
		},
	}
	for _, tt := range tests {
		efm, err := NewEfm(tt.errorformat)
		if err != nil {
			t.Errorf("NewEfm(%v) got an unexpected error: %v", tt.errorformat, err)
		}

		for _, c := range tt.cases {
			if got := efm.Match(c.in); !reflect.DeepEqual(got, c.want) {
				t.Errorf("efm: %v, efm.Match(%v) =\n%#v\nwant:\n %#v",
					tt.errorformat, c.in, got, c.want)
			}
		}
	}
}

func TestNewEfmRejectsTruncatedDirective(t *testing.T) {
	tests := []struct {
		name   string
		format string
	}{
		{name: "percent", format: `%`},
		{name: "percent after escape", format: `%%%`},
		{name: "skip", format: `%*`},
		{name: "empty unclosed class", format: `%*[`},
		{name: "unclosed class", format: `%*[a-z`},
		{name: "skip escape", format: `%*\`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if efm, err := NewEfm(tt.format); efm != nil || err == nil {
				t.Errorf("NewEfm(%q) = %v, %v; want nil and a format error", tt.format, efm, err)
			}
		})
	}
}
