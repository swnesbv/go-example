package slider

import (
	"context"
	"net/http"

	"m/authtoken"
	"m/connect"
	"m/options"
	"m/render"
)

// selectedPaths: FIX(B) — non-nil слайс.
func selectedPaths(r *http.Request) []string {
	flags := r.Form["img"]
	paths := r.Form["path"]
	pfile := make([]string, 0)
	for k, v := range flags {
		if k >= len(paths) {
			break
		}
		if on, _ := options.ParseBool(v); on {
			pfile = append(pfile, paths[k])
		}
	}
	return pfile
}

func CollectionAll(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	owner := cls.User_id

	switch r.Method {
	case http.MethodGet:
		listArt, listSch, listPd, listPh, ok := sliderLists(w, pg, owner)
		if !ok {
			return
		}
		rows, err := qCollection(w, pg.Pool, owner)
		if err != nil {
			return
		}
		list, err := allCollection(w, rows)
		if err != nil {
			return
		}
		type ListSelect struct {
			List []*Collection
			Art  []*Article
			Sch  []*Schedule
			PrvD []*Provision_d
			PrvH []*Provision_h
		}
		render.Page(w, ListSelect{List: list, Art: listArt, Sch: listSch, PrvD: listPd, PrvH: listPh},
			"./tpl/navbar.html", "./tpl/slider/all_collection.html", "./tpl/base.html")

	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		pfile := selectedPaths(r)
		title := r.FormValue("title")
		description := r.FormValue("description")
		collectionID := r.FormValue("collection_id")
		toCollection := ToNullInt64(r.FormValue("to_collection"))
		toArt := ToNullInt64(r.FormValue("to_art"))
		toSch := ToNullInt64(r.FormValue("to_sch"))
		toPrvD := ToNullInt64(r.FormValue("to_prv_d"))
		toPrvH := ToNullInt64(r.FormValue("to_prv_h"))

		ltT, err := options.PsFormString(w, r, "lt_t")
		if err != nil {
			return
		}
		ltD, err := options.PsFormString(w, r, "lt_d")
		if err != nil {
			return
		}
		if len(ltT) != len(ltD) {
			http.Error(w, "lt_t и lt_d должны быть одинаковой длины", http.StatusBadRequest)
			return
		}

		_, err = pg.Pool.Exec(context.Background(),
			"INSERT INTO slider (collection_id, title, description, owner, to_collection, to_art, to_sch, to_prv_d, to_prv_h, lt_t, lt_d, pfile, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,now())",
			collectionID, title, description, owner, toCollection, toArt, toSch, toPrvD, toPrvH, ltT, ltD, pfile)
		if err != nil {
			http.Error(w, "insert error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-slider", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func UpColl(w http.ResponseWriter, r *http.Request) {
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	owner := cls.User_id

	s, err := authorSl(w, pg.Pool, id, owner)
	if err != nil {
		return
	}
	if s.To_collection == nil {
		http.Error(w, "slider has no collection", http.StatusBadRequest)
		return
	}
	c, err := authorColl(w, pg.Pool, *s.To_collection, owner)
	if err != nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		listArt, listSch, listPd, listPh, ok := sliderLists(w, pg, owner)
		if !ok {
			return
		}
		type ListSelect struct {
			S    *Slider
			C    *Collection
			Art  []*Article
			Sch  []*Schedule
			PrvD []*Provision_d
			PrvH []*Provision_h
		}
		render.Page(w, ListSelect{S: s, C: c, Art: listArt, Sch: listSch, PrvD: listPd, PrvH: listPh},
			"./tpl/navbar.html", "./tpl/slider/update_collection.html", "./tpl/base.html")

	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		pfile := selectedPaths(r)
		flag, err := options.ParseBool(r.FormValue("completed"))
		if err != nil {
			http.Error(w, "bad completed flag", http.StatusBadRequest)
			return
		}
		str := "UPDATE slider SET pfile=$3, completed=$4, updated_at=$5 WHERE id=$1 AND owner=$2"
		if err := selectImg(w, pg.Pool, s, str, pfile, id, owner, flag); err != nil {
			return
		}
		http.Redirect(w, r, "/all-slider", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func AllSlider(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	rows, err := qSlider(w, pg.Pool, cls.User_id)
	if err != nil {
		return
	}
	list, err := allSl(w, rows)
	if err != nil {
		return
	}
	render.Page(w, list, "./tpl/navbar.html", "./tpl/slider/all_slider.html", "./tpl/base.html")
}

func DetSlider(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	i, err := authorSl(w, pg.Pool, id, cls.User_id)
	if err != nil {
		return
	}
	render.Page(w, i, "./tpl/navbar.html", "./tpl/slider/detail.html", "./tpl/base.html")
}