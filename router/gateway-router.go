package router

import (
	"AuthService/middleware"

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
	hotelProxyHandler := middleware.ErrorHandler(middleware.AuthenticationMiddleware(gr.JWTSecret, hotelProxy))
	r.Handle("/hotel", hotelProxyHandler)
	r.Handle("/hotel/*", hotelProxyHandler)

	bookingProxy := middleware.ProxyMiddleware(gr.BookingProxyBaseURL, "/booking", nil)
	bookingProxyHandler := middleware.ErrorHandler(middleware.AuthenticationMiddleware(gr.JWTSecret, bookingProxy))
	r.Handle("/booking", bookingProxyHandler)
	r.Handle("/booking/*", bookingProxyHandler)
}
