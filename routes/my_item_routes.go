package routes

import (
	"github.com/eryajf/go-ldap-admin/controller"
	"github.com/eryajf/go-ldap-admin/middleware"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

// InitMyItemRoutes 初始化my_item相关路由
func InitMyItemRoutes(r *gin.RouterGroup, authMiddleware *jwt.GinJWTMiddleware) gin.IRoutes {
	myItem := r.Group("/myItem")
	// 开启jwt认证中间件
	myItem.Use(authMiddleware.MiddlewareFunc())
	// 开启casbin鉴权中间件
	myItem.Use(middleware.CasbinMiddleware())
	{
		myItem.POST("/add", controller.MyItem.Create)
		myItem.PUT("/update", controller.MyItem.Update)
		myItem.DELETE("/delete", controller.MyItem.Delete)
	}

	return r
}
