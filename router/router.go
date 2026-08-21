package router

import (
	"net/http"

	"myapi/router/middleware"
	"myapi/service"

	"github.com/gin-gonic/gin"

	// 1. 导入 swaggo 相关包
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	// 2. 导入刚才生成的 docs 包，注意路径是你的 module 名 + docs
	_ "myapi/docs"
)

// InitRouter 初始化路由
func InitRouter(g *gin.Engine) {
	middlewares := []gin.HandlerFunc{}
	// Middlewares.
	g.Use(gin.Recovery())     //放崩溃
	g.Use(middleware.NoCache) //禁止缓存
	g.Use(middleware.Options) //处理跨域预检
	g.Use(middleware.Secure)  //加安全头
	g.Use(middlewares...)

	// 新增 Swagger 路由
	g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 404 Handler.
	g.NoRoute(func(c *gin.Context) {
		c.String(http.StatusNotFound, "The incorrect API route.")
	})

	// The health check handlers 路由分组
	router := g.Group("/user")
	{
		//添加用户
		router.POST("/addUser", service.AddUser)
		//查询用户
		router.GET("/selectUser", service.SelectUser)

		//删除用户
		router.DELETE("/deleteUser", service.DeleteUser)

		//修改密码
		router.PUT("/updateUser", service.UpdateUser)
	}

}
