package router

import (
	"net/http"

	"m/booking"
	"m/provision"
	"m/recording"
	"m/schedule"
)

func registerPlanningRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/all-prv-days", provision.PrvAllD)
	mux.HandleFunc("/all-prv-hours", provision.PrvAllH)
	mux.HandleFunc("/creat-days", provision.CreatDays)
	mux.HandleFunc("/creat-hours", provision.CreatHours)
	mux.HandleFunc("/id-prv-days", provision.IdPrvDays)
	mux.HandleFunc("/id-prv-hours", provision.IdPrvHours)

	mux.HandleFunc("/all-bkg", booking.BkgAll)
	mux.HandleFunc("/creat-bkg", booking.Creat)
	mux.HandleFunc("/update-bkg", booking.UpBkg)
	mux.HandleFunc("/creat-period-days", booking.Period)
	mux.HandleFunc("/creat-period-hours", booking.PeriodHours)
	mux.HandleFunc("/search-period-days", booking.SearchDays)
	mux.HandleFunc("/search-period-hours", booking.SearcHours)

	mux.HandleFunc("/creat-schedule", schedule.Creat)
	mux.HandleFunc("/all-schedule", schedule.SchAll)
	mux.HandleFunc("/all-selection", schedule.SchSelect)

	mux.HandleFunc("/all-recording", recording.RcgAll)
	mux.HandleFunc("/creat-period", recording.Period)
	mux.HandleFunc("/all-sch-search", recording.Search)
}
