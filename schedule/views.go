package schedule

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"m/options"
)

func psForm(w http.ResponseWriter, r *http.Request) ([]time.Time, error) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return nil, err
	}
	list := make([]time.Time, 0, len(r.Form["list"]))
	for _, v := range r.Form["list"] {
		if v == "" {
			continue
		}
		t, err := time.ParseInLocation("2006-01-02T15:04:05", v+":00", time.UTC)
		if err != nil {
			http.Error(w, "bad hour value: "+v, http.StatusBadRequest)
			return nil, err
		}
		h, _ := time.Parse(time.TimeOnly, t.Format(time.TimeOnly))
		list = append(list, h)
	}
	return list, nil
}

func selection(hours, occupied []string) []string {
	m := make(map[string]bool, len(occupied))
	for _, i := range occupied {
		m[i] = true
	}
	var slt []string
	for _, i := range hours {
		if !m[i] {
			slt = append(slt, i)
		}
	}
	return slt
}

// FIX(D): массивы -> []time.Time -> строки "15:04:05" (без regex-нормализации).
func allSelect(w http.ResponseWriter, rows pgx.Rows) ([]*Schedule, error) {
	defer rows.Close()
	var list []*Schedule
	for rows.Next() {
		i := new(Schedule)
		var hh, oo []time.Time
		if err := rows.Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
			&i.St_hour, &i.En_hour, &hh, &oo,
			&i.Completed, &i.Created_at, &i.Updated_at); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return nil, err
		}
		i.Hours = options.FmtHours(hh)
		i.Occupied = options.FmtHours(oo)
		i.Hours = selection(i.Hours, i.Occupied)
		list = append(list, i)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "rows error", http.StatusInternalServerError)
		return nil, err
	}
	return list, nil
}

func allSch(w http.ResponseWriter, rows pgx.Rows) ([]*Schedule, error) {
	defer rows.Close()
	var list []*Schedule
	for rows.Next() {
		i := new(Schedule)
		var hh, oo []time.Time
		if err := rows.Scan(&i.Id, &i.Title, &i.Description, &i.Owner,
			&i.St_hour, &i.En_hour, &hh, &oo,
			&i.Completed, &i.Created_at, &i.Updated_at); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return nil, err
		}
		i.Hours = options.FmtHours(hh)
		i.Occupied = options.FmtHours(oo)
		list = append(list, i)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "rows error", http.StatusInternalServerError)
		return nil, err
	}
	return list, nil
}