package routes

import (
	"github.com/eryajf/go-ldap-admin/controller"
	"github.com/eryajf/go-ldap-admin/middleware"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

// InitItemRoutes 初始化item相关路由
func InitItemRoutes(r *gin.RouterGroup, authMiddleware *jwt.GinJWTMiddleware) gin.IRoutes {
	item := r.Group("/item")
	// 开启jwt认证中间件
	item.Use(authMiddleware.MiddlewareFunc())
	// 开启casbin鉴权中间件
	item.Use(middleware.CasbinMiddleware())
	{
		item.GET("/list", controller.Item.List)
	}

	return r
}
