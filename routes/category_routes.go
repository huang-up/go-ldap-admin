package routes

import (
	"github.com/eryajf/go-ldap-admin/controller"
	"github.com/eryajf/go-ldap-admin/middleware"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

func InitCategoryRoutes(r *gin.RouterGroup, authMiddleware *jwt.GinJWTMiddleware) gin.IRoutes {
	category := r.Group("/category")
	// 开启jwt认证中间件
	category.Use(authMiddleware.MiddlewareFunc())
	// 开启casbin鉴权中间件
	category.Use(middleware.CasbinMiddleware())
	{
		category.GET("/list", controller.Category.List)
	}

	return r
}
