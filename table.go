package table

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strings"
)

type Table struct {
	Headers []string
	Rows    [][]string
}

type Alignment uint8

const (
	AlignLeft Alignment = iota
	AlignCenter
	AlignRight
)

type RendererOption func(*Renderer) error

func WithHeaders(headers []string) RendererOption {
	return func(r *Renderer) error {
		r.headers = slices.Clone(headers)
		return nil
	}
}

func WithSeparator(sep rune) RendererOption {
	return func(r *Renderer) error {
		if sep == 0 {
			return fmt.Errorf("invalid separator given")
		}
		r.separator = sep
		return nil
	}
}

func WithMaxColumnCount(column int) RendererOption {
	return func(r *Renderer) error {
		if column < 1 {
			return fmt.Errorf("max column count must be greater than 0")
		}
		r.maxColumnCount = column
		return nil
	}
}

const noMaxColumn = -1

type Renderer struct {
	headers        []string
	rows           [][]string
	separator      rune
	columns        []column
	maxColumnCount int
}

func Render(w io.Writer, tbl *Table) error {
	var opts []RendererOption
	if len(tbl.Headers) > 0 {
		o := WithHeaders(tbl.Headers)
		opts = append(opts, o)
	}
	r, err := New(opts...)
	if err != nil {
		return err
	}
	for _, row := range tbl.Rows {
		if err := r.Append(row); err != nil {
			return err
		}
	}
	return r.Render(w)
}

func New(options ...RendererOption) (*Renderer, error) {
	r := new(Renderer)
	r.separator = ' '
	r.maxColumnCount = noMaxColumn
	for _, o := range options {
		if err := o(r); err != nil {
			return nil, err
		}
	}
	if len(r.headers) > r.maxColumnCount && r.maxColumnCount != noMaxColumn {
		return nil, fmt.Errorf("headers exceed maximum column count")
	}
	if len(r.headers) > 0 {
		r.columns = make([]column, len(r.headers))
		for i := range r.headers {
			r.columns[i].Width = len(r.headers[i])
		}
	}
	return r, nil
}

func (r *Renderer) Append(row []string) error {
	if r.maxColumnCount != noMaxColumn && len(row) > r.maxColumnCount {
		return fmt.Errorf("too many columns: maximum is %d", r.maxColumnCount)
	}
	if len(r.headers) > 0 && len(row) > len(r.headers) {
		return fmt.Errorf("too many columns: maximum is %d", len(r.headers))
	}

	count := len(row)
	if r.maxColumnCount != noMaxColumn {
		count = r.maxColumnCount
	} else if len(r.headers) > 0 {
		count = len(r.headers)
	}
	row = slices.Clone(row)
	row = append(row, make([]string, count-len(row))...)

	if len(r.columns) == 0 {
		r.columns = make([]column, len(row))
	}
	if len(row) > len(r.columns) {
		count = len(row) - len(r.columns)
		r.columns = append(r.columns, make([]column, count)...)
	}

	for i := range row {
		r.columns[i].Width = max(r.columns[i].Width, len(row[i]))
	}
	r.rows = append(r.rows, row)
	return nil
}

func (r *Renderer) Render(w io.Writer) error {
	for i := range r.columns {
		if r.columns[i].Padding == 0 {
			r.columns[i].Padding++
		}
	}
	ws := bufio.NewWriter(w)
	for i := range r.headers {
		if i > 0 && r.separator != 0 {
			_, err := ws.WriteRune(r.separator)
			if err != nil {
				return err
			}
		}
		if err := r.columns[i].Write(ws, r.headers[i]); err != nil {
			return err
		}
	}
	if len(r.headers) > 0 {
		if _, err := ws.WriteRune('\n'); err != nil {
			return err
		}
	}
	for i, row := range r.rows {
		if i > 0 {
			_, err := ws.WriteRune('\n')
			if err != nil {
				return err
			}
		}
		for i := range row {
			if i > 0 && r.separator != 0 {
				_, err := ws.WriteRune(r.separator)
				if err != nil {
					return err
				}
			}
			if err := r.columns[i].Write(ws, row[i]); err != nil {
				return err
			}
		}
	}
	return ws.Flush()
}

type column struct {
	Width    int
	MaxWidth int
	Padding  int
	align    Alignment
}

func (c column) Write(ws io.Writer, str string) error {
	pad := strings.Repeat(" ", c.Padding)
	if _, err := io.WriteString(ws, pad); err != nil {
		return err
	}
	if _, err := io.WriteString(ws, str); err != nil {
		return err
	}
	if len(str) < c.Width {
		rest := strings.Repeat(" ", c.Width-len(str))
		_, err := io.WriteString(ws, rest)
		if err != nil {
			return err
		}
	}
	if _, err := io.WriteString(ws, pad); err != nil {
		return err
	}
	return nil
}
