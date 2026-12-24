package sitemap

import (
	"net/http"
	"strings"

	"m/connect"
	"m/render"
)

// safeHost: r.Host попадает в XML без экранирования (text/template),
// оставляем только допустимые символы host:port.
// FIX(QF1001): позитивная проверка «разрешён → continue» вместо !(... || ...).
func safeHost(h string) string {
	if strings.TrimSpace(h) == "" {
		return "localhost"
	}
	for _, c := range h {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			strings.ContainsRune(".-:[]", c) {
			continue
		}
		return "localhost"
	}
	return h
}

func SitemapHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	pg, e := connect.ConnSql()
	if e != nil {
		http.Error(w, "db unavailable", http.StatusInternalServerError)
		return
	}
	rows, err := qSpArt(w, pg.Pool)
	if err != nil {
		return
	}
	list, err := allSpArt(w, rows)
	if err != nil {
		return
	}
	type SitemapData struct {
		Host     string
		Articles []*Article
	}
	render.XML(w, SitemapData{Host: safeHost(r.Host), Articles: list}, "./sitemap.xml")
}