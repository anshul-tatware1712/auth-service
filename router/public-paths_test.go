package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsPublicHotelRequest(t *testing.T) {
	cases := []struct {
		method string
		path   string
		want   bool
	}{
		{http.MethodGet, "/hotel/api/v1/hotel/search", true},
		{http.MethodGet, "/hotel/api/v1/hotel/42", true},
		{http.MethodGet, "/hotel/api/v1/room-category/hotel/42", true},
		{http.MethodGet, "/hotel/api/v1/hotel/mine", false},
		{http.MethodPost, "/hotel/api/v1/hotel", false},
		{http.MethodDelete, "/hotel/api/v1/hotel/42", false},
		{http.MethodPost, "/hotel/api/v1/room/reserve", false},
		{http.MethodGet, "/hotel/api/v1/room/reserve", false},
		{http.MethodGet, "/hotel/api/v1/hotelier", false},
	}

	for _, c := range cases {
		request := httptest.NewRequest(c.method, c.path, nil)
		if got := isPublicHotelRequest(request); got != c.want {
			t.Errorf("%s %s: expected %v, got %v", c.method, c.path, c.want, got)
		}
	}
}
