package slider

import (
	"archive/zip"
	"context"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"m/authtoken"
	"m/connect"
	"m/options"
	"m/render"
)

// sliderSelect — общий набор данных для форм создания/обновления слайдера
// (раньше одинаковый локальный struct дублировался в четырёх хендлерах).
type sliderSelect struct {
	I    *Slider
	Art  []*Article
	Sch  []*Schedule
	PrvD []*Provision_d
	PrvH []*Provision_h
}

func CreatCollection(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, nil, "./tpl/navbar.html", "./tpl/slider/add_collection.html", "./tpl/base.html")
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 20<<20)
		file, handler, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "zip file required", http.StatusBadRequest)
			return
		}
		defer func() { _ = file.Close() }()

		sid := randomString(4)
		fpath := "./sfl/static/collection/" + cls.Email + "/" + sid + "/"

		archive, err := zip.NewReader(file, handler.Size)
		if err != nil {
			http.Error(w, "bad zip: "+err.Error(), http.StatusBadRequest)
			return
		}

		list := make([]string, 0, len(archive.File))
		for _, f := range archive.File {
			name := filepath.Clean(f.Name)
			// Защита от Zip Slip: запись только внутрь fpath.
			if filepath.IsAbs(name) || strings.HasPrefix(name, "..") {
				http.Error(w, "invalid zip entry path", http.StatusBadRequest)
				return
			}
			filePath := filepath.Join(fpath, name)
			if !strings.HasPrefix(filePath, filepath.Clean(fpath)+string(os.PathSeparator)) {
				http.Error(w, "invalid zip entry path", http.StatusBadRequest)
				return
			}
			if f.FileInfo().IsDir() {
				if err := os.MkdirAll(filePath, 0o750); err != nil {
					http.Error(w, "mkdir error", http.StatusInternalServerError)
					return
				}
				continue // каталоги не попадают в pfile
			}
			if f.UncompressedSize64 > 10<<20 {
				http.Error(w, "zip entry too large", http.StatusBadRequest)
				return
			}
			if err := os.MkdirAll(filepath.Dir(filePath), 0o750); err != nil {
				http.Error(w, "mkdir error", http.StatusInternalServerError)
				return
			}
			src, err := f.Open()
			if err != nil {
				http.Error(w, "zip open error", http.StatusInternalServerError)
				return
			}
			dst, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o640)
			if err != nil {
				_ = src.Close()
				http.Error(w, "create error", http.StatusInternalServerError)
				return
			}
			_, err = io.Copy(dst, io.LimitReader(src, 10<<20))
			_ = src.Close()
			_ = dst.Close()
			if err != nil {
				http.Error(w, "write error", http.StatusInternalServerError)
				return
			}
			list = append(list, "/static/collection/"+cls.Email+"/"+sid+"/"+filepath.ToSlash(name))
		}

		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		_, err = pg.Pool.Exec(context.Background(),
			"INSERT INTO collection (collection_id, owner, pfile, created_at) VALUES ($1,$2,$3,now())",
			sid, cls.User_id, list)
		if err != nil {
			http.Error(w, "insert error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-collection", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func CreatSlider(w http.ResponseWriter, r *http.Request) {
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
		render.Page(w, sliderSelect{Art: listArt, Sch: listSch, PrvD: listPd, PrvH: listPh},
			"./tpl/navbar.html", "./tpl/slider/slider.html", "./tpl/base.html")

	case http.MethodPost:
		title := r.FormValue("title")
		description := r.FormValue("description")
		toArt := ToNullInt64(r.FormValue("to_art"))
		toSch := ToNullInt64(r.FormValue("to_sch"))
		toPrvD := ToNullInt64(r.FormValue("to_prv_d"))
		toPrvH := ToNullInt64(r.FormValue("to_prv_h"))

		sid := randomString(8)

		ltT, err := options.PsFormString(w, r, "lt_t")
		if err != nil {
			return
		}
		ltD, err := options.PsFormString(w, r, "lt_d")
		if err != nil {
			return
		}
		noImg, err := options.PsFormString(w, r, "no_img")
		if err != nil {
			return
		}
		pfile, err := psFormI(w, r, cls, sid)
		if err != nil {
			return
		}
		if len(ltT) != len(ltD) {
			http.Error(w, "lt_t и lt_d должны быть одинаковой длины", http.StatusBadRequest)
			return
		}
		if noImg != nil {
			pfile = noImg
		}
		_, err = pg.Pool.Exec(context.Background(),
			"INSERT INTO slider (collection_id, title, description, owner, to_art, to_sch, to_prv_d, to_prv_h, lt_t, lt_d, pfile, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,now())",
			sid, title, description, owner, toArt, toSch, toPrvD, toPrvH, ltT, ltD, pfile)
		if err != nil {
			http.Error(w, "insert error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/all-slider", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// sliderLists — общая загрузка списков для форм создания/обновления.
func sliderLists(w http.ResponseWriter, pg *connect.PgPool, owner int) ([]*Article, []*Schedule, []*Provision_d, []*Provision_h, bool) {
	rowsArt, err := qArt(w, pg.Pool, owner)
	if err != nil {
		return nil, nil, nil, nil, false
	}
	listArt, err := allArt(w, rowsArt)
	if err != nil {
		return nil, nil, nil, nil, false
	}
	rowsSch, err := qSch(w, pg.Pool, owner)
	if err != nil {
		return nil, nil, nil, nil, false
	}
	listSch, err := allSch(w, rowsSch)
	if err != nil {
		return nil, nil, nil, nil, false
	}
	rowsPd, err := qPrvD(w, pg.Pool, owner)
	if err != nil {
		return nil, nil, nil, nil, false
	}
	listPd, err := allPrvD(w, rowsPd)
	if err != nil {
		return nil, nil, nil, nil, false
	}
	rowsPh, err := qPrvH(w, pg.Pool, owner)
	if err != nil {
		return nil, nil, nil, nil, false
	}
	listPh, err := allPrvH(w, rowsPh)
	if err != nil {
		return nil, nil, nil, nil, false
	}
	return listArt, listSch, listPd, listPh, true
}

func UpSlKey(w http.ResponseWriter, r *http.Request) {
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	owner := cls.User_id
	i, err := authorSl(w, pg.Pool, id, owner)
	if err != nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		listArt, listSch, listPd, listPh, ok := sliderLists(w, pg, owner)
		if !ok {
			return
		}
		render.Page(w, sliderSelect{I: i, Art: listArt, Sch: listSch, PrvD: listPd, PrvH: listPh},
			"./tpl/navbar.html", "./tpl/slider/update_key.html", "./tpl/base.html")

	case http.MethodPost:
		// Каждое поле независимо: "" — старое значение, "nil" — сброс, число — новое.
		toArt := keepInt(r.FormValue("to_art"), i.To_art)
		toSch := keepInt(r.FormValue("to_sch"), i.To_sch)
		toPrvD := keepInt(r.FormValue("to_prv_d"), i.To_prv_d)
		toPrvH := keepInt(r.FormValue("to_prv_h"), i.To_prv_h)

		flag, err := options.ParseBool(r.FormValue("completed"))
		if err != nil {
			http.Error(w, "bad completed flag", http.StatusBadRequest)
			return
		}
		_, err = pg.Pool.Exec(context.Background(),
			"UPDATE slider SET to_art=$3, to_sch=$4, to_prv_d=$5, to_prv_h=$6, completed=$7, updated_at=now() WHERE id=$1 AND owner=$2",
			id, owner, toArt, toSch, toPrvD, toPrvH, flag)
		if err != nil {
			http.Error(w, "update error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/detail-slider?id="+strconv.Itoa(i.Id), http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func UpSlText(w http.ResponseWriter, r *http.Request) {
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	owner := cls.User_id
	i, err := authorSl(w, pg.Pool, id, owner)
	if err != nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		listArt, listSch, listPd, listPh, ok := sliderLists(w, pg, owner)
		if !ok {
			return
		}
		render.Page(w, sliderSelect{I: i, Art: listArt, Sch: listSch, PrvD: listPd, PrvH: listPh},
			"./tpl/navbar.html", "./tpl/slider/update_text.html", "./tpl/base.html")

	case http.MethodPost:
		title := r.FormValue("title")
		description := r.FormValue("description")
		ltT, err := options.PsFormString(w, r, "lt_t")
		if err != nil {
			return
		}
		ltD, err := options.PsFormString(w, r, "lt_d")
		if err != nil {
			return
		}
		delT, err := psDelStr(w, r, ltT, "del_t")
		if err != nil {
			return
		}
		delD, err := psDelStr(w, r, ltD, "del_d")
		if err != nil {
			return
		}
		t := delList(ltT, delT)
		d := delList(ltD, delD)
		if len(t) != len(d) {
			http.Error(w, "lt_t и lt_d должны быть одинаковой длины", http.StatusBadRequest)
			return
		}
		flag, err := options.ParseBool(r.FormValue("completed"))
		if err != nil {
			http.Error(w, "bad completed flag", http.StatusBadRequest)
			return
		}
		// Один UPDATE вместо нескольких веток switch.
		_, err = pg.Pool.Exec(context.Background(),
			"UPDATE slider SET title=$3, description=$4, lt_t=$5, lt_d=$6, completed=$7, updated_at=now() WHERE id=$1 AND owner=$2",
			id, owner, title, description, t, d, flag)
		if err != nil {
			http.Error(w, "update error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/detail-slider?id="+strconv.Itoa(i.Id), http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func UpSlImg(w http.ResponseWriter, r *http.Request) {
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	owner := cls.User_id
	i, err := authorSl(w, pg.Pool, id, owner)
	if err != nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		listArt, listSch, listPd, listPh, ok := sliderLists(w, pg, owner)
		if !ok {
			return
		}
		render.Page(w, sliderSelect{I: i, Art: listArt, Sch: listSch, PrvD: listPd, PrvH: listPh},
			"./tpl/navbar.html", "./tpl/slider/update_img.html", "./tpl/base.html")

	case http.MethodPost:
		delfl, err := psDelImg(w, r)
		if err != nil {
			return
		}
		// Удалять можно только файлы из каталога этого пользователя (path traversal).
		prefix := "/static/slider/" + cls.Email + "/"
		for _, v := range delfl {
			if !strings.HasPrefix(v, prefix) || strings.Contains(v, "..") {
				http.Error(w, "bad file path", http.StatusBadRequest)
				return
			}
		}
		pfile, err := psFormI(w, r, cls, i.Collection_id)
		if err != nil {
			return
		}
		flag, err := options.ParseBool(r.FormValue("completed"))
		if err != nil {
			http.Error(w, "bad completed flag", http.StatusBadRequest)
			return
		}
		// Один UPDATE: остаток + новые файлы.
		combined := append(delList(i.Pfile, delfl), pfile...)
		_, err = pg.Pool.Exec(context.Background(),
			"UPDATE slider SET pfile=$3, completed=$4, updated_at=now() WHERE id=$1 AND owner=$2",
			id, owner, combined, flag)
		if err != nil {
			http.Error(w, "update error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		// Файлы удаляем только после успешного обновления БД.
		for _, v := range delfl {
			if err := os.Remove("./sfl" + v); err != nil && !os.IsNotExist(err) {
				log.Printf("slider: remove file: %v", err)
			}
		}
		http.Redirect(w, r, "/detail-slider?id="+strconv.Itoa(i.Id), http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}