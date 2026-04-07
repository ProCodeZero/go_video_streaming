package proxy

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

func SetupProxy(targetPath string) gin.HandlerFunc {
	target := os.Getenv("USER_SVC_URL")
	url, _ := url.Parse(target)

	proxy := httputil.NewSingleHostReverseProxy(url)

	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = url.Host
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte("Service unavailable"))
	}

	return func(c *gin.Context) {
		c.Request.URL.Path = targetPath
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
