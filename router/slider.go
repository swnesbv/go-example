package router

import (
	"net/http"

	"m/slider"
)

func registerSliderRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/add-collection", slider.CreatCollection)
	mux.HandleFunc("/all-collection", slider.CollectionAll)
	mux.HandleFunc("/update-collection", slider.UpColl)
	mux.HandleFunc("/add-slider", slider.CreatSlider)
	mux.HandleFunc("/all-slider", slider.AllSlider)
	mux.HandleFunc("/detail-slider", slider.DetSlider)
	mux.HandleFunc("/update-slider-key", slider.UpSlKey)
	mux.HandleFunc("/update-slider-text", slider.UpSlText)
	mux.HandleFunc("/update-slider-img", slider.UpSlImg)
}
