package router

import (
	"backend/controller"
	middlewares "backend/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {

	r := gin.Default()
	v1 := r.Group("/api/v1")
	v1.POST("/register", controller.UserRegisterHandler)
	v1.POST("/login", controller.UserLoginHandler)
	v1.POST("/refresh_token", controller.RefreshTokenHandler)
	//
	v1.Use(middlewares.JWTAuthMiddleware())
	{
		v1.GET("/community", controller.CommunityHandler)
		v1.GET("community/:id", controller.CommunityDetailHandler)
		v1.POST("/post", controller.CreatePostHandler)
		v1.GET("/post/:id", controller.GetPostDetailHandler)
		v1.GET("/post/list", controller.GetPostListHandler)
		//
		v1.POST("/post/review", controller.PostReviewHandler)
		v1.POST("/post/like", controller.PostLikeHandler)
	}

	// 测试路由,验证JWT中间件
	r.GET("/ping", middlewares.JWTAuthMiddleware(), func(c *gin.Context) {
		c.JSON(200, gin.H{
			"msg": "pong",
		})
	})
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"msg": "404",
		})
	})
	return r
}
