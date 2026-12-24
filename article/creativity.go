package article

import (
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

func Creativity(w http.ResponseWriter, r *http.Request) {
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		render.Page(w, nil, "./tpl/navbar.html", "./tpl/art/creativity.html", "./tpl/base.html")
	case http.MethodPost:
		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		title := strings.TrimSpace(r.FormValue("title"))
		description := r.FormValue("description")
		if title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}
		_, err := pg.Pool.Exec(context.Background(),
			"INSERT INTO article (title, description, owner, created_at) VALUES ($1,$2,$3,now())",
			title, description, cls.User_id)
		if err != nil {
			http.Error(w, "insert error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/author-id-article", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func UpArt(w http.ResponseWriter, r *http.Request) {
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	cls, err := authtoken.SqlToken(w, r)
	if cls == nil || err != nil {
		return
	}
	pg, e := connect.ConnSql()
	if e != nil { // раньше e не проверялась перед pg.Pool
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	art, err := authorArt(w, pg.Pool, id, cls)
	if err != nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		render.Page(w, art, "./tpl/navbar.html", "./tpl/art/update.html", "./tpl/base.html")
	case http.MethodPost:
		flag, err := options.ParseBool(r.FormValue("completed"))
		if err != nil {
			http.Error(w, "bad completed flag", http.StatusBadRequest)
			return
		}
		title := strings.TrimSpace(r.FormValue("title"))
		description := r.FormValue("description")
		if title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}
		// КРИТИЧНО: был QueryRow без Scan — UPDATE не выполнялся никогда.
		_, err = pg.Pool.Exec(context.Background(),
			"UPDATE article SET title=$3, description=$4, completed=$5, updated_at=now() WHERE id=$1 AND owner=$2",
			id, cls.User_id, title, description, flag)
		if err != nil {
			http.Error(w, "update error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/author-id-article", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func DelArt(w http.ResponseWriter, r *http.Request) {
	id, err := options.IdUrl(w, r)
	if err != nil {
		return
	}
	cls, err := authtoken.OnToken(w, r)
	if cls == nil || err != nil {
		return
	}
	switch r.Method {
	case http.MethodGet:
		data := struct{ Items string }{Items: cls.Email}
		render.Page(w, data, "./tpl/navbar.html", "./tpl/art/delete.html", "./tpl/base.html")
	case http.MethodPost:
		// Исправлен путь: файлы лежат в ./sfl/static/..., а не ./static/...
		fpath := "./sfl/static/img/art/" + cls.Email + "/" + strconv.Itoa(id)
		if err := options.DelFolder(fpath); err != nil {
			log.Printf("article: del folder: %v", err)
		}
		pg, e := connect.ConnSql()
		if e != nil {
			http.Error(w, "db unavailable", http.StatusInternalServerError)
			return
		}
		_, err := pg.Pool.Exec(context.Background(),
			"DELETE FROM article WHERE id=$1 AND owner=$2", id, cls.User_id)
		if err != nil {
			http.Error(w, "delete error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/author-id-article", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func ImgArt(w http.ResponseWriter, r *http.Request) {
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
	i, err := authorArt(w, pg.Pool, id, cls)
	if err != nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		render.Page(w, i, "./tpl/navbar.html", "./tpl/art/img.html", "./tpl/base.html")
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // лимит 10 МБ
		file, handler, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "file required: "+err.Error(), http.StatusBadRequest)
			return
		}
		defer func() { _ = file.Close() }()

		flname := filepath.Base(handler.Filename)
		switch strings.ToLower(filepath.Ext(flname)) {
		case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
		default:
			http.Error(w, "unsupported image type", http.StatusBadRequest)
			return
		}

		sid := strconv.Itoa(id)
		fpath := "./sfl/static/img/art/" + cls.Email + "/" + sid + "/"
		fname := fpath + flname
		fle := "/static/img/art/" + cls.Email + "/" + sid + "/" + flname

		if err := os.MkdirAll(fpath, 0o750); err != nil {
			http.Error(w, "mkdir error", http.StatusInternalServerError)
			return
		}
		img, err := os.Create(fname)
		if err != nil {
			http.Error(w, "create error", http.StatusInternalServerError)
			return
		}
		if _, err := io.Copy(img, file); err != nil {
			_ = img.Close()
			http.Error(w, "write error", http.StatusInternalServerError)
			return
		}
		if err := img.Close(); err != nil {
			http.Error(w, "close error", http.StatusInternalServerError)
			return
		}

		_, err = pg.Pool.Exec(context.Background(),
			"UPDATE article SET img=$3, updated_at=now() WHERE id=$1 AND owner=$2",
			id, cls.User_id, fle)
		if err != nil {
			http.Error(w, "update error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		// Старый файл удаляем только после успешного сохранения нового;
		// путь исправлен: "./sfl" + URL (было "." + URL — файл не находился).
		if i.Img != nil && *i.Img != fle {
			if err := os.Remove("./sfl" + *i.Img); err != nil && !os.IsNotExist(err) {
				log.Printf("article: remove old img: %v", err)
			}
		}
		// Было: редирект на дисковый путь fname. Теперь — на URL.
		http.Redirect(w, r, fle, http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func DelImgArt(w http.ResponseWriter, r *http.Request) {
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
	i, err := authorArt(w, pg.Pool, id, cls)
	if err != nil {
		return
	}

	switch r.Method {
	case http.MethodGet:
		render.Page(w, i, "./tpl/navbar.html", "./tpl/art/imgdel.html", "./tpl/base.html")
	case http.MethodPost:
		if i.Img != nil { // была nil-паника при отсутствии картинки
			if err := os.Remove("./sfl" + *i.Img); err != nil && !os.IsNotExist(err) {
				log.Printf("article: remove img: %v", err)
			}
		}
		_, err = pg.Pool.Exec(context.Background(),
			"UPDATE article SET img=$3, updated_at=now() WHERE id=$1 AND owner=$2",
			id, cls.User_id, nil)
		if err != nil {
			http.Error(w, "update error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/author-id-article", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}