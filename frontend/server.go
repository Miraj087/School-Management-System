package frontend

import (
	"embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed index.html app.js styles.css
var files embed.FS

func RegisterRoutes(router *gin.Engine) {
	router.GET("/", func(c *gin.Context) {
		index, err := files.ReadFile("index.html")
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	})
	router.StaticFS("/assets", http.FS(files))
}
