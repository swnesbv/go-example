// pagination/main.go
package pagination

import (
	"net/http"
	"strconv"
)

func InvalidArgument(w http.ResponseWriter) {
	http.Error(w, "Invalid argument(s)", http.StatusBadRequest)
}

// PageNumber: 0, отрицательные и нечисловые значения — ошибка.
func PageNumber(r *http.Request) (int, error) {
	pageNumberStr := r.URL.Query().Get("page")
	if pageNumberStr == "" {
		return 1, nil
	}
	p, err := strconv.Atoi(pageNumberStr)
	if err != nil {
		return 0, err
	}
	if p < 1 {
		return 0, strconv.ErrRange
	}
	return p, nil
}