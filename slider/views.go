package slider

import (
	"context"
	"errors"
	"io"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"m/authtoken"
	"m/options"
)

func selectImg(w http.ResponseWriter, conn *pgxpool.Pool, i *Slider, str string,
	pfile []string, id, owner int, flag bool) error {
	if pfile == nil {
		pfile = i.Pfile
	}
	_, err := conn.Exec(context.Background(), str, id, owner, options.NonNil(pfile), flag, time.Now())
	if err != nil {
		http.Error(w, "update error", http.StatusInternalServerError)
	}
	return err
}

func allCollection(w http.ResponseWriter, rows pgx.Rows) ([]*Collection, error) {
	defer rows.Close()
	var list []*Collection
	for rows.Next() {
		i := new(Collection)
		if err := rows.Scan(&i.Id, &i.Collection_id, &i.Owner, &i.Pfile,
			&i.Completed, &i.Created_at, &i.Updated_at); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return nil, err
		}
		list = append(list, i)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "rows error", http.StatusInternalServerError)
		return nil, err
	}
	return list, nil
}

func scanSliderRows(w http.ResponseWriter, rows pgx.Rows) ([]*Slider, error) {
	defer rows.Close()
	var list []*Slider
	for rows.Next() {
		i := new(Slider)
		if err := rows.Scan(&i.Id, &i.Collection_id, &i.Title, &i.Description, &i.Owner,
			&i.To_collection, &i.To_art, &i.To_sch, &i.To_prv_d, &i.To_prv_h,
			&i.Lt_t, &i.Lt_d, &i.Pfile, &i.Completed, &i.Created_at, &i.Updated_at); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return nil, err
		}
		list = append(list, i)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "rows error", http.StatusInternalServerError)
		return nil, err
	}
	return list, nil
}

func allSl(w http.ResponseWriter, rows pgx.Rows) ([]*Slider, error) {
	return scanSliderRows(w, rows)
}

func authorColl(w http.ResponseWriter, conn *pgxpool.Pool, id, owner int) (*Collection, error) {
	i := new(Collection)
	err := conn.QueryRow(context.Background(),
		"SELECT "+collCols+" FROM collection WHERE id=$1 AND owner=$2", id, owner).
		Scan(&i.Id, &i.Collection_id, &i.Owner, &i.Pfile,
			&i.Completed, &i.Created_at, &i.Updated_at)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "collection not found", http.StatusNotFound)
		} else {
			http.Error(w, "db query error", http.StatusInternalServerError)
		}
		return nil, err
	}
	return i, nil
}

func authorSl(w http.ResponseWriter, conn *pgxpool.Pool, id, owner int) (*Slider, error) {
	i := new(Slider)
	err := conn.QueryRow(context.Background(),
		"SELECT "+slCols+" FROM slider WHERE id=$1 AND owner=$2", id, owner).
		Scan(&i.Id, &i.Collection_id, &i.Title, &i.Description, &i.Owner,
			&i.To_collection, &i.To_art, &i.To_sch, &i.To_prv_d, &i.To_prv_h,
			&i.Lt_t, &i.Lt_d, &i.Pfile, &i.Completed, &i.Created_at, &i.Updated_at)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "slider not found", http.StatusNotFound)
		} else {
			http.Error(w, "db query error", http.StatusInternalServerError)
		}
		return nil, err
	}
	return i, nil
}

func scanIds(w http.ResponseWriter, rows pgx.Rows) ([]int, error) {
	defer rows.Close()
	var list []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return nil, err
		}
		list = append(list, id)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "rows error", http.StatusInternalServerError)
		return nil, err
	}
	return list, nil
}

func allArt(w http.ResponseWriter, rows pgx.Rows) ([]*Article, error) {
	ids, err := scanIds(w, rows)
	if err != nil {
		return nil, err
	}
	list := make([]*Article, 0, len(ids))
	for _, id := range ids {
		list = append(list, &Article{Id: id})
	}
	return list, nil
}

func allSch(w http.ResponseWriter, rows pgx.Rows) ([]*Schedule, error) {
	ids, err := scanIds(w, rows)
	if err != nil {
		return nil, err
	}
	list := make([]*Schedule, 0, len(ids))
	for _, id := range ids {
		list = append(list, &Schedule{Id: id})
	}
	return list, nil
}

func allPrvD(w http.ResponseWriter, rows pgx.Rows) ([]*Provision_d, error) {
	ids, err := scanIds(w, rows)
	if err != nil {
		return nil, err
	}
	list := make([]*Provision_d, 0, len(ids))
	for _, id := range ids {
		list = append(list, &Provision_d{Id: id})
	}
	return list, nil
}

func allPrvH(w http.ResponseWriter, rows pgx.Rows) ([]*Provision_h, error) {
	ids, err := scanIds(w, rows)
	if err != nil {
		return nil, err
	}
	list := make([]*Provision_h, 0, len(ids))
	for _, id := range ids {
		list = append(list, &Provision_h{Id: id})
	}
	return list, nil
}

func delList(src, del []string) []string {
	list := make([]string, 0, len(src))
	for _, v := range src {
		if !slices.Contains(del, v) {
			list = append(list, v)
		}
	}
	return list
}

func psDelStr(w http.ResponseWriter, r *http.Request, del []string, str string) ([]string, error) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return nil, err
	}
	flags := r.Form[str]
	list := make([]string, 0, len(flags))
	for k, v := range flags {
		if k >= len(del) {
			break
		}
		if flag, _ := options.ParseBool(v); flag {
			list = append(list, del[k])
		}
	}
	return list, nil
}

func psDelImg(w http.ResponseWriter, r *http.Request) ([]string, error) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "bad multipart form", http.StatusBadRequest)
		return nil, err
	}
	flags := r.Form["del"]
	paths := r.Form["path"]
	list := make([]string, 0, len(flags))
	for k, v := range flags {
		if k >= len(paths) {
			break
		}
		if flag, _ := options.ParseBool(v); flag {
			list = append(list, paths[k])
		}
	}
	return list, nil
}

// psFormI: FIX(B) — возвращаем non-nil слайс (иначе INSERT пишет NULL).
func psFormI(w http.ResponseWriter, r *http.Request, cls *authtoken.Claims, sid string) ([]string, error) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "bad multipart form: "+err.Error(), http.StatusBadRequest)
		return nil, err
	}
	list := make([]string, 0)
	if r.MultipartForm == nil {
		return list, nil
	}
	for _, fh := range r.MultipartForm.File["file"] {
		flname := filepath.Base(fh.Filename)
		if flname == "" || flname == "." {
			continue
		}
		fpath := "./sfl/static/slider/" + cls.Email + "/" + sid + "/"
		fname := fpath + flname
		fle := "/static/slider/" + cls.Email + "/" + sid + "/" + flname

		if err := os.MkdirAll(fpath, 0o750); err != nil {
			http.Error(w, "mkdir error", http.StatusInternalServerError)
			return nil, err
		}
		src, err := fh.Open()
		if err != nil {
			http.Error(w, "open error", http.StatusInternalServerError)
			return nil, err
		}
		dst, err := os.Create(fname)
		if err != nil {
			_ = src.Close()
			http.Error(w, "create error", http.StatusInternalServerError)
			return nil, err
		}
		_, err = io.Copy(dst, io.LimitReader(src, 10<<20))
		_ = src.Close()
		_ = dst.Close()
		if err != nil {
			http.Error(w, "write error", http.StatusInternalServerError)
			return nil, err
		}
		list = append(list, fle)
	}
	return list, nil
}

func ToNullInt64(s string) *int {
	i, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &i
}

func keepInt(form string, old *int) *int {
	if form == "" {
		return old
	}
	return ToNullInt64(form)
}

func randomString(n int) string {
	b := make([]byte, n)
	for k := range b {
		b[k] = byte(randInt('a', 'z'))
	}
	return string(b)
}

func randInt(min, max int) int {
	return min + rand.Intn(max-min+1)
}