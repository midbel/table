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

func WithDefaultAlignment(align Alignment) RendererOption {
	return func(r *Renderer) error {
		switch align {
		case AlignLeft:
		case AlignRight:
		case AlignCenter:
		default:
			return fmt.Errorf("invalid alignment value")
		}
		r.defaultAlign = align
		return nil
	}
}

func WithDefaultPadding(padding int) RendererOption {
	return func(r *Renderer) error {
		if padding < 0 {
			return fmt.Errorf("padding can not be negative")
		}
		r.defaultPadding = padding
		return nil
	}
}

type ColumnOption func(*column) error

func WithAlignment(align Alignment) ColumnOption {
	return func(c *column) error {
		switch align {
		case AlignLeft:
		case AlignRight:
		case AlignCenter:
		default:
			return fmt.Errorf("invalid alignment value")
		}
		c.Align = align
		return nil
	}
}

func WithPadding(padding int) ColumnOption {
	return func(c *column) error {
		if padding < 0 {
			return fmt.Errorf("padding can not be negative")
		}
		c.Padding = padding
		return nil
	}
}

func WithMaxWidth(size int) ColumnOption {
	return func(c *column) error {
		if size <= 0 {
			return fmt.Errorf("size can not be negative or equal to 0")
		}
		c.MaxWidth = size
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

	defaultPadding int
	defaultAlign   Alignment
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
	r := &Renderer{
		separator: ' ',
		maxColumnCount: noMaxColumn,
		defaultAlign: AlignLeft,
		defaultPadding: 1,
	}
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
			r.columns[i].Padding = r.defaultPadding
			r.columns[i].Align = r.defaultAlign
		}
	}
	return r, nil
}

func (r *Renderer) SetColumn(index int, options ...ColumnOption) error {
	if index < 0 || index >= len(r.columns) {
		return fmt.Errorf("invalid column index")
	}
	for _, o := range options {
		col := r.columns[index]
		if err := o(&col); err != nil {
			return err
		}
		r.columns[index] = col
	}
	return nil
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
	if len(r.rows) == 0 {
		return nil
	}
	r.adjustColumns()

	ws := bufio.NewWriter(w)
	if err := r.writeHeaders(ws); err != nil {
		return err
	}
	if err := r.writeRows(ws); err != nil {
		return err
	}
	return ws.Flush()
}

func (r *Renderer) writeRows(ws *bufio.Writer) error {
	for i, row := range r.rows {
		if i > 0 {
			_, err := ws.WriteRune('\n')
			if err != nil {
				return err
			}
		}
		for i := range r.columns {
			if i > 0 && r.separator != 0 {
				_, err := ws.WriteRune(r.separator)
				if err != nil {
					return err
				}
			}
			var str string
			if i < len(row) {
				str =  row[i]
			}
			if err := r.columns[i].Write(ws, str); err != nil {
				return err
			}
		}
	}
	return nil	
}

func (r *Renderer) writeHeaders(ws *bufio.Writer) error {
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
	return nil
}

func (r *Renderer) adjustColumns() {
	for i := range r.columns {
		if r.columns[i].Padding == 0 {
			r.columns[i].Padding = r.defaultPadding
		}
		if r.columns[i].Align == 0 {
			r.columns[i].Align = r.defaultAlign
		}
	}
}

type column struct {
	Width    int
	MaxWidth int
	Padding  int
	Align    Alignment
}

func (c column) Size() int {
	if c.MaxWidth == 0 {
		return c.Width
	}
	return min(c.Width, c.MaxWidth)
}

func (c column) Write(ws io.Writer, str string) error {
	if len(str) > c.Size() {
		str = str[:c.Size()]
	}
	parts := make([]string, 0, 5)
	if c.Padding > 0 {
		parts = append(parts, strings.Repeat(" ", c.Padding))
	}
	switch c.Align {
	case AlignLeft:
		parts = append(parts, str)
		if len(str) < c.Size() {
			rest := strings.Repeat(" ", c.Size()-len(str))
			parts = append(parts, rest)
		}
	case AlignRight:
		if len(str) < c.Size() {
			rest := strings.Repeat(" ", c.Size()-len(str))
			parts = append(parts, rest)
		}
		parts = append(parts, str)
	case AlignCenter:
		offset := (c.Size() - len(str)) / 2
		parts = append(parts, strings.Repeat(" ", offset))
		parts = append(parts, str)
		rest := c.Size() - offset - len(str)
		parts = append(parts, strings.Repeat(" ", rest))
	default:
		return fmt.Errorf("unsupported alignment given")
	}
	if c.Padding > 0 {
		parts = append(parts, strings.Repeat(" ", c.Padding))
	}
	for _, p := range parts {
		if len(p) == 0 {
			continue
		}
		if _, err := io.WriteString(ws, p); err != nil {
			return err
		}
	}
	return nil
}
