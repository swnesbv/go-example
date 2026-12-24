package router

import (
	"net/http"

	"m/article"
	"m/search"
	"m/sitemap"
	"m/sqlcsv"
)

func registerArticleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/allarticle", article.Allarticle)
	mux.HandleFunc("/detail-art", article.DetArt)
	mux.HandleFunc("/author-id-article", article.UsAllArt)
	mux.HandleFunc("/creativity", article.Creativity)
	mux.HandleFunc("/update-art", article.UpArt)
	mux.HandleFunc("/delete-art", article.DelArt)
	mux.HandleFunc("/img-art", article.ImgArt)
	mux.HandleFunc("/del-img-art", article.DelImgArt)
	mux.HandleFunc("/onauth", article.OnAuth)

	mux.HandleFunc("/csv-imp-art", sqlcsv.ImpArt)
	mux.HandleFunc("/csv-exp-art", sqlcsv.ExpArt)
	mux.HandleFunc("/csv-imp-ssc", sqlcsv.ImpSch)
	mux.HandleFunc("/csv-exp-ssc", sqlcsv.ExpSch)

	mux.HandleFunc("/search", search.SearchHandler)
	mux.HandleFunc("/sitemap.xml", sitemap.SitemapHandler)
}
