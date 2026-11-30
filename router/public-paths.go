package router

import (
	"net/http"
	"strings"
)

var publicHotelPrefixes = []string{
	"/hotel/api/v1/hotel",
	"/hotel/api/v1/room-category",
}

const privateHotelPath = "/hotel/api/v1/hotel/mine"

func isPublicHotelRequest(r *http.Request) bool {
	if r.Method != http.MethodGet {
		return false
	}
	path := strings.TrimRight(r.URL.Path, "/")
	if path == privateHotelPath {
		return false
	}
	for _, prefix := range publicHotelPrefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}
