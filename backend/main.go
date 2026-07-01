package main

import (
	"backend/database"
	"backend/handlers"
	"backend/middleware"
	"net/http"
	"os"

	"github.com/lunny/tango"
)

func main() {
	database.InitDB()

	t := tango.Classic()

	t.Use(middleware.Cors())

	t.Group("/api", func(g *tango.Group) {
		g.Group("/auth", func(a *tango.Group) {
			a.Post("/register", new(handlers.RegisterAction))
			a.Post("/login", new(handlers.LoginAction))
		})

		g.Group("/protected", func(p *tango.Group) {
			p.Use(middleware.RequireAuth())
			p.Get("/dashboard", new(handlers.DashboardAction))
			
			p.Group("/admin", func(admin *tango.Group) {
				admin.Use(middleware.RequireRole("Admin"))
				admin.Get("/dashboard", new(handlers.AdminDashboardAction))
			})
		})
	})

    // Serve Angular static files
    staticDir := "../frontend/dist/frontend/browser"
    // Fallback to index.html for SPA routes
    // Serve root path ("/") to index.html for SPA entry point
    t.Get("/", func(ctx *tango.Context) error {
        http.ServeFile(ctx.ResponseWriter, ctx.Req(), staticDir+"/index.html")
        return nil
    })
    // Serve static files and fallback to index.html for other routes
    t.Get("/*filepath", func(ctx *tango.Context) error {
        // Serve static files and fallback to index.html
        path := staticDir + ctx.Req().URL.Path
        if info, err := os.Stat(path); err == nil && !info.IsDir() {
            http.ServeFile(ctx.ResponseWriter, ctx.Req(), path)
            return nil
        }
        // fallback to index.html
        http.ServeFile(ctx.ResponseWriter, ctx.Req(), staticDir+"/index.html")
            return nil
    })

	    	t.Run("127.0.0.1:8081")
}
