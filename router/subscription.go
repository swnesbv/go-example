package router

import (
	"net/http"

	"m/owner_ssc"
	"m/subscription"
)

func registerSubscriptionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/all-ssc", owner_ssc.OwrAllSsc)
	mux.HandleFunc("/detail-ssc", owner_ssc.DetOwrSsc)
	mux.HandleFunc("/del-ssc", owner_ssc.OwrDelSsc)
	mux.HandleFunc("/adduser-ssc", owner_ssc.AddSscUs)
	mux.HandleFunc("/addroom-ssc", owner_ssc.AddSscGr)
	mux.HandleFunc("/up-owner-ssc", owner_ssc.OwrUpSsc)

	mux.HandleFunc("/subscription", subscription.AllSsc)
	mux.HandleFunc("/user-ssc", subscription.ToUpUsSsc)
	mux.HandleFunc("/group-ssc", subscription.ToUpGroupSsc)
	mux.HandleFunc("/all-touser-ssc", subscription.ToUsAllSsc)
	mux.HandleFunc("/all-to-room-ssc", subscription.ToGroupAllSsc)
}
