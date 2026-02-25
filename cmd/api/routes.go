package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (app *application) routes() http.Handler {
	g := gin.Default()
	api := g.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			// events
			v1.GET("/events", app.getEvents)
			v1.GET("/events/:id", app.getEvent)

			// attendees
			v1.GET("/events/:id/attendees", app.getAttendeesByEvent)
			v1.GET("/attendees/:id/events", app.getEventsByAttendee)

			// authorization
			v1.POST("/auth/register", app.register)
			v1.POST("/auth/login", app.login)
		}

		auth := v1.Group("/")
		auth.Use(app.AuthMiddleware())
		{
			// protected events
			auth.POST("/events", app.createEvent)
			auth.PUT("/events/:id", app.updateEvent)
			auth.DELETE("/events/:id", app.deleteEvent)

			// protected attendees
			auth.POST("/events/:id/attendees/:userId", app.createAttendee)
			auth.DELETE("/events/:id/attendees/:userId", app.deleteAttendee)

		}

		// swagger
		g.GET("/swagger/*any", func(ctx *gin.Context) {
			if ctx.Request.RequestURI == "/swagger/" {
				ctx.Redirect(302, "/swagger/index.html")
			}
			ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("http://localhost:8080/swagger/doc.json"))(ctx)
		})
	}

	return g
}
