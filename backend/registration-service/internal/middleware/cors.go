package middleware

import (
	"github.com/gin-gonic/gin"
)

func CORS(ctx *gin.Context) {
    origin := ctx.Request.Header.Get("Origin")

    if origin != "" {
        ctx.Header("Access-Control-Allow-Origin", origin)
        ctx.Header("Vary", "Origin")
    }

    // ctx.Header("Access-Control-Allow-Credentials", "true")
    ctx.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS,HEAD")
    ctx.Header("Access-Control-Allow-Headers",
        "Content-Type, Authorization, X-Requested-With, Accept, Origin, Cache-Control, Pragma, Date, If-Modified-Since, X-Flowable-User, X-Flowable-Tenant, X-API-Key")
    ctx.Header("Access-Control-Max-Age", "86400")

    if ctx.Request.Method == "OPTIONS" {
        ctx.AbortWithStatus(204)
        return
    }

    ctx.Next()
}
