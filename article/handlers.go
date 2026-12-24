package article

import (
	"net/http"
	"strconv"

	"m/authtoken"
	"m/connect"
	"m/options"
	"m/pagination"
	"m/render"
)

func Allarticle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	pg, err := connect.ConnSql()
	if err != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}

	count, err := qArtCount(r.Context(), w, pg.Pool)
	if err != nil {
		return
	}

	p, err := pagination.PageNumber(r)
	if err != nil {
		pagination.InvalidArgument(w)
		return
	}

	const size = 5
	// FIX: записи именно текущей страницы (на последней может быть меньше size).
	records := count - size*(p-1)
	if records > size {
		records = size
	}
	if records < 0 {
		records = 0
	}
	a := pagination.Args{
		Max:     5,
		Pos:     1,
		Page:    p,
		Records: records,
		Total:   count,
		Size:    size,
	}
	pgn, err := pagination.NewPn(a)
	if err != nil {
		pagination.InvalidArgument(w)
		return
	}

	rows, err := qArt(r.Context(), w, pg.Pool, size, size*(p-1))
	if err != nil {
		return
	}
	list, err := allArt(w, rows)
	if err != nil {
		return
	}

	type ListPgn struct {
		Articles []*Article
		Pgn      *pagination.Pagination
	}
	render.Page(w, ListPgn{Articles: list, Pgn: pgn},
		"./tpl/navbar.html", "./tpl/pagination/pagination.html", "./tpl/art/all.html", "./tpl/base.html")
}

func UsAllArt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, err := connect.ConnSql()
	if err != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	rows, err := qUsArt(r.Context(), w, pg.Pool, cls.User_id)
	if err != nil {
		return
	}
	list, err := userArt(w, rows)
	if err != nil {
		return
	}
	render.Page(w, list, "./tpl/navbar.html", "./tpl/art/author_id_article.html", "./tpl/base.html")
}

func DetArt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	pg, err := connect.ConnSql()
	if err != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	art, err := idArt(w, pg.Pool, id)
	if err != nil {
		return
	}
	s, err := idSlider(pg.Pool, id)
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
		return
	}

	if len(s.Lt_t) != len(s.Lt_d) || len(s.Lt_t) != len(s.Pfile) {
		http.Error(w, "slider data length mismatch", http.StatusInternalServerError)
		return
	}
	sl := make([]LSl, 0, len(s.Lt_t))
	for k := range s.Lt_t {
		sl = append(sl, LSl{Id: strconv.Itoa(k), T: s.Lt_t[k], D: s.Lt_d[k], F: s.Pfile[k]})
	}

	type ListSelect struct {
		Art Article
		Sl  []LSl
	}
	render.Page(w, ListSelect{Art: art, Sl: sl},
		"./tpl/navbar.html", "./tpl/slider/slider_css.html", "./tpl/slider/slider_js.html",
		"./tpl/slider/index.html", "./tpl/art/detail.html", "./tpl/base.html")
}