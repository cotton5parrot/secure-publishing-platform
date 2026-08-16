package utils

import "github.com/gin-gonic/gin"

func GenerateRouter() *gin.Engine {
	router := gin.Default()
	err := router.SetTrustedProxies(nil)
	if err != nil {
		panic(err)
	}
	return router
}
