package middleware

import (
	"github.com/lunny/tango"
	"net/http"
)

func Cors() tango.HandlerFunc {
	return func(ctx *tango.Context) {
		ctx.Header().Set("Access-Control-Allow-Origin", "*")
		ctx.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		ctx.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		if ctx.Req().Method == "OPTIONS" {
			ctx.WriteHeader(http.StatusOK)
			return
		}
		ctx.Next()
	}
}
