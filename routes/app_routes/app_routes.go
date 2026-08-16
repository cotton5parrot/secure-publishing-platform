package app_routes

import (
	"github.com/example/secure-publishing-platform/internal/articles"
	"github.com/example/secure-publishing-platform/internal/middleware"
	"github.com/example/secure-publishing-platform/internal/pages"
	"github.com/example/secure-publishing-platform/utils"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"strconv"
)

func Init(r *gin.Engine) {
	appRoutes := r.Group("/v1/")
	appRoutes.Use(middleware.ValidateTransactionId())
	{
		appRoutes.GET("/articles", getArticles)
		appRoutes.GET("/articles/:slug", getArticle)
		appRoutes.GET("/about", getAbout)
	}
}

func getArticles(c *gin.Context) {
	articleSummaries := articles.GetArticles()

	if rawLimit := c.Query("limit"); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil || limit <= 0 {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"message": "limit must be a positive integer",
				"status":  http.StatusBadRequest,
			})
			return
		}

		articleSummaries = articles.GetRecentArticles(limit)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "success",
		"status":   http.StatusOK,
		"articles": articleSummaries,
	})
}

func getArticle(c *gin.Context) {
	transactionId, _ := middleware.GetTransactionHeader(c)

	slug := c.Param("slug")
	log.Printf("retrieving article with id %s", slug)

	article, err := articles.GetArticle(slug)
	if err != nil {
		reqErr := utils.GenerateError("invalid_request", "failed to retrieve article", http.StatusBadRequest, transactionId.TransactionId, nil)
		utils.WriteErrorLog(reqErr)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"message": "failure",
			"status":  http.StatusInternalServerError,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"status":  http.StatusOK,
		"article": article,
	})
}

func getAbout(c *gin.Context) {
	transactionId, _ := middleware.GetTransactionHeader(c)

	aboutContent, err := pages.GetAboutContent("about")
	if err != nil {
		reqErr := utils.GenerateError("invalid_request", "failed to retrieve about content", http.StatusBadRequest, transactionId.TransactionId, nil)
		utils.WriteErrorLog(reqErr)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"message": "failure",
			"status":  http.StatusInternalServerError,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"status":  http.StatusOK,
		"about":   aboutContent,
	})
}
