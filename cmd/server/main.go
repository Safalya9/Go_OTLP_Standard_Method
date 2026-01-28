package main

import (
	"goappnew/internal/auth"
	"goappnew/internal/booking"
	"goappnew/internal/checkout"
	"goappnew/pkg/database"
	otelsetup "goappnew/pkg/otel"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func main() {

	// Initialize OTEL (Traces, Logs, Metrics)
	cleanup := otelsetup.InitTelemetry()
	defer cleanup()

	r := gin.Default()

	// Enable Automatic HTTP Tracing
	r.Use(otelgin.Middleware("goapp-service"))

	dbConn := database.Connect()

	// API Routers
	auth.RegisterAuthRoutes(r, dbConn)
	booking.RegisterBookingRoutes(r, dbConn)
	checkout.RegisterCheckoutRoutes(r, dbConn)

	r.Run(":8080")
}
