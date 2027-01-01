package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/template"

	"github.com/reviewdog/errorformat"
	"github.com/reviewdog/errorformat/fmts"
	"github.com/reviewdog/errorformat/writer"
)

const usageMessage = "" +
	`Usage: errorformat [flags] [errorformat ...]

errorformat reads compiler/linter/static analyzer result from STDIN, formats
them by given 'errorformat' (90% compatible with Vim's errorformat. :h
errorformat), and outputs formated result to STDOUT.

Example:
	$ echo '/path/to/file:14:28: error message\nfile2:3:4: msg' | errorformat "%f:%l:%c: %m"
	/path/to/file|14 col 28| error message
	file2|3 col 4| msg

	$ golint ./... | errorformat -name=golint

The -f flag specifies an alternate format for the entry, using the
syntax of package template.  The default output is equivalent to -f
'{{.String}}'. The struct being passed to the template is:

	type Entry struct {
		// name of a file
		Filename string
		// line number
		Lnum int
		// End of line number if the item is multiline
		EndLnum int
		// column number (first column is 1)
		Col int
		// End of column number if the item has range
		EndCol int
		// true: "col" is visual column
		// false: "col" is byte index
		Vcol bool
		// error number
		Nr int
		// search pattern used to locate the error
		Pattern string
		// description of the error
		Text string
		// type of the error, 'E', '1', etc.
		Type rune
		// true: recognized error message
		Valid bool

		// -- Extensions (Go version only) --

		// Original error lines (often one line. more than one line for multi-line
		// errorformat. :h errorformat-multi-line)
		Lines []string
	}
`

func usage() {
	fmt.Fprintf(os.Stderr, "%s", usageMessage)
	fmt.Fprintln(os.Stderr, "Flags:")
	flag.PrintDefaults()
	os.Exit(2)
}

type option struct {
	entryFmt  string
	writerFmt string
	name      string
	list      bool
}

func main() {
	opt := option{}
	sarifOpt := writer.SarifOption{}
	flag.StringVar(&opt.entryFmt, "f", "{{.String}}", "format template for -w=template")
	flag.StringVar(&opt.writerFmt, "w", "template", "writer format (template|checkstyle|json|jsonl|sarif)")
	flag.StringVar(&opt.name, "name", "", "defined errorformat name")
	flag.BoolVar(&opt.list, "list", false, "list defined errorformats")
	flag.StringVar(&sarifOpt.ToolName, "sarif.tool-name", "", "Tool name for Sarif writer format. Use -name flag if available.")
	flag.Usage = usage
	flag.Parse()
	errorformats := flag.Args()
	if err := run(os.Stdin, os.Stdout, errorformats, opt, sarifOpt); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(r io.Reader, w io.Writer, efms []string, opt option, sarifOpt writer.SarifOption) error {
	if opt.list {
		fs := fmts.DefinedFmts()
		out := make([]string, 0, len(fs))
		for _, f := range fs {
			out = append(out, fmt.Sprintf("%s\t\t%s - %s", f.Name, f.Description, f.URL))
		}
		sort.Strings(out)
		fmt.Fprintln(w, strings.Join(out, "\n"))
		return nil
	}

	if opt.name != "" {
		f, ok := fmts.DefinedFmts()[opt.name]
		if !ok {
			return fmt.Errorf("%q is not defined", opt.name)
		}
		efms = f.Errorformat
		if sarifOpt.ToolName == "" {
			sarifOpt.ToolName = opt.name
		}
	}

	var ewriter writer.Writer

	switch opt.writerFmt {
	case "template", "":
		fm := template.FuncMap{
			"join": strings.Join,
		}
		tmpl, err := template.New("main").Funcs(fm).Parse(opt.entryFmt)
		if err != nil {
			return err
		}
		ewriter = writer.NewTemplate(tmpl, w)
	case "checkstyle":
		ewriter = writer.NewCheckStyle(w)
	case "json":
		ewriter = writer.NewJSONArray(w)
	case "jsonl":
		ewriter = writer.NewJSONL(w)
	case "sarif":
		var err error
		ewriter, err = writer.NewSarif(w, sarifOpt)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown writer: -w=%v", opt.writerFmt)
	}
	efm, err := errorformat.NewErrorformat(efms)
	if err != nil {
		return err
	}
	s := efm.NewScanner(r)
	for s.Scan() {
		if err := ewriter.Write(s.Entry()); err != nil {
			return err
		}
	}
	// Do not flush after a scan error, so that an incomplete result is not
	// written as a complete document.
	if err := s.Err(); err != nil {
		return err
	}
	if buffered, ok := ewriter.(writer.BufWriter); ok {
		return buffered.Flush()
	}
	return nil
}
