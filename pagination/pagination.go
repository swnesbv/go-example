// pagination/pagination.go
package pagination

import "errors"

type Args struct {
	Max     int
	Pos     int
	Page    int
	Records int
	Total   int
	Size    int
}

const (
	ErrPageNo     = errBase + "page > pages"
	errBase       = "error in pagination: "
	errInvSize    = errBase + "Size <= 0"
	errResultSize = errBase + "Results > Size"
	errRecordSize = errBase + "Results > Records"
	errInvPage    = errBase + "Page < 1"
	errInvMax     = errBase + "Max < 1"
	errInvPos     = errBase + "Pos < 0"
)

func (a *Args) pages() (int, error) {
	p := (a.Total-1)/a.Size + 1
	if p < 1 {
		p = 1 // пустая таблица — одна (пустая) страница
	}
	if a.Page > p {
		return p, errors.New(ErrPageNo)
	}
	return p, nil
}

// check: раньше Max <= 0 приводил к панике make([]Entry, negative) в Entries().
func (a *Args) check() error {
	if a.Size <= 0 {
		return errors.New(errInvSize)
	}
	if a.Page < 1 {
		return errors.New(errInvPage)
	}
	if a.Max < 1 {
		return errors.New(errInvMax)
	}
	if a.Pos < 0 {
		return errors.New(errInvPos)
	}
	if a.Records > a.Size {
		return errors.New(errResultSize)
	}
	if a.Records > a.Total {
		return errors.New(errRecordSize)
	}
	return nil
}

type Pagination struct {
	pages int
	args  *Args
}

func NewPn(a Args) (*Pagination, error) {
	if err := a.check(); err != nil {
		return nil, err
	}
	p, err := a.pages()
	if err != nil {
		return nil, err
	}
	if p < a.Max {
		a.Max = p
	}
	return &Pagination{pages: p, args: &a}, nil
}

func (p *Pagination) Prev() int {
	if p.args.Page <= 1 {
		return 0
	}
	return p.args.Page - 1
}

func (p *Pagination) Page() int { return p.args.Page }

func (p *Pagination) Next() int {
	if p.args.Page >= p.pages {
		return 0
	}
	return p.args.Page + 1
}

func (p *Pagination) Records() int { return p.args.Records }
func (p *Pagination) Total() int   { return p.args.Total }
func (p *Pagination) Size() int    { return p.args.Size }
func (p *Pagination) Pages() int   { return p.pages }

type Entry struct {
	Active bool
	Number int
}

func (p *Pagination) Entries() []Entry {
	sn := p.args.Page - p.args.Pos
	if sn < 0 {
		sn = 0
	} else if p.args.Max-p.args.Pos+p.args.Page > p.pages {
		sn = p.pages - p.args.Max
	}
	sn++

	r := make([]Entry, p.args.Max)
	for i := range r {
		r[i] = Entry{Number: sn + i, Active: sn+i == p.args.Page}
	}
	return r
}