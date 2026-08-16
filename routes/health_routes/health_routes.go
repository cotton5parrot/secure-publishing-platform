package health_routes

import "github.com/gin-gonic/gin"

// Init
// sets up the health check routes for the app.
// Following endpoints defined:
// - "/healthz": Basic health endpoint to verify app is running.
// - "/readyz": Readiness check endpoint to verify app is ready to handle articles.
func Init(r *gin.Engine) {
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{})
	})
	r.GET("/readyz", func(c *gin.Context) {
		c.JSON(200, gin.H{})
	})
}
