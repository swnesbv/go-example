package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewReturnsNotFoundForUnknownPath(t *testing.T) {
	handler := New()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/route-that-does-not-exist", nil)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("ожидался статус %d, получен %d", http.StatusNotFound, recorder.Code)
	}
}
