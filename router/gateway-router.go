package router

import (
	"AuthService/middleware"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type GatewayRouterConfig struct {
	JWTSecret           []byte
	ProxyBaseURL        string
	HotelProxyBaseURL   string
	BookingProxyBaseURL string
}

type GatewayRouter struct {
	GatewayRouterConfig
}

func NewGatewayRouter(cfg GatewayRouterConfig) Router {
	return &GatewayRouter{GatewayRouterConfig: cfg}
}

func (gr *GatewayRouter) Register(r chi.Router) {
	proxy := middleware.ProxyMiddleware(gr.ProxyBaseURL, "/user", nil)
	proxyHandler := middleware.ErrorHandler(middleware.AuthenticationMiddleware(gr.JWTSecret, proxy))
	r.Handle("/user", proxyHandler)
	r.Handle("/user/*", proxyHandler)

	hotelProxy := middleware.ProxyMiddleware(gr.HotelProxyBaseURL, "/hotel", nil)
	publicHotelHandler := middleware.ErrorHandler(hotelProxy)
	protectedHotelHandler := middleware.ErrorHandler(middleware.AuthenticationMiddleware(gr.JWTSecret, hotelProxy))
	hotelHandler := func(w http.ResponseWriter, req *http.Request) {
		if isPublicHotelRequest(req) {
			publicHotelHandler(w, req)
			return
		}
		protectedHotelHandler(w, req)
	}
	r.HandleFunc("/hotel", hotelHandler)
	r.HandleFunc("/hotel/*", hotelHandler)

	bookingProxy := middleware.ProxyMiddleware(gr.BookingProxyBaseURL, "/booking", nil)
	bookingProxyHandler := middleware.ErrorHandler(middleware.AuthenticationMiddleware(gr.JWTSecret, bookingProxy))
	r.Handle("/booking", bookingProxyHandler)
	r.Handle("/booking/*", bookingProxyHandler)
}
