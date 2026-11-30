package middleware

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
)

func ProxyMiddleware(baseURL string, prefix string, next HandlerFunc) HandlerFunc {
	target, err := url.Parse(baseURL)
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" {
		return func(http.ResponseWriter, *http.Request) error {
			return NewHTTPError(http.StatusInternalServerError, "invalid proxy target")
		}
	}

	prefix = "/" + strings.Trim(prefix, "/")
	if prefix == "/" {
		prefix = ""
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("Upstream proxy request failed: %v", err)
		writeError(w, NewHTTPError(http.StatusBadGateway, "upstream service unavailable"))
	}

	return func(w http.ResponseWriter, r *http.Request) error {
		if prefix != "" && r.URL.Path != prefix && !strings.HasPrefix(r.URL.Path, prefix+"/") {
			if next == nil {
				return NewHTTPError(http.StatusNotFound, "not found")
			}
			return next(w, r)
		}

		proxyRequest := r.Clone(r.Context())
		proxyRequest.Header = r.Header.Clone()
		proxyRequest.Header.Del("X-User-ID")
		proxyRequest.Header.Del("X-User-Role")
		if userID, ok := AuthenticatedUserID(r); ok {
			proxyRequest.Header.Set("X-User-ID", strconv.Itoa(userID))
		}
		if role, ok := AuthenticatedRole(r); ok {
			proxyRequest.Header.Set("X-User-Role", role)
		}

		// strip the gateway prefix so the upstream service sees its own route paths
		if prefix != "" {
			trimmedPath := strings.TrimPrefix(r.URL.Path, prefix)
			if trimmedPath == "" {
				trimmedPath = "/"
			}
			proxyRequest.URL.Path = trimmedPath
			if r.URL.RawPath != "" {
				proxyRequest.URL.RawPath = strings.TrimPrefix(r.URL.RawPath, prefix)
			}
		}

		proxy.ServeHTTP(w, proxyRequest)
		return nil
	}
}
