package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.LoadHTMLGlob("web/templates/*")
	r.Static("/static", "web/static")
	r.Static("/css", "web/css")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	r.POST("/engine", func(c *gin.Context) {
		symbols := c.PostForm("symbols")

		table := map[rune]string{
			'🜂': "Fire → Transformation",
			'🜄': "Water → Dissolution",
			'🜁': "Air → Expansion",
			'🜃': "Earth → Fixation",
		}

		var result []string
		for _, r := range symbols {
			if val, ok := table[r]; ok {
				result = append(result, val)
			}
		}

		c.JSON(200, gin.H{"result": strings.Join(result, " + ")})
	})

	r.Run(":8080")
}
