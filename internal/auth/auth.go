package auth

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
)

func RegisterAuthRoutes(r *gin.Engine, db *sql.DB) {

	r.POST("/register", func(c *gin.Context) {

		tracer := otel.Tracer("auth-handler")
		ctx, span := tracer.Start(c.Request.Context(), "Register User Flow")
		defer span.End()

		log.Println("🔹 /register called")
		span.AddEvent("Register API called")

		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			log.Println("❌ Invalid request:", err)
			span.RecordError(err)

			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		_, err := db.ExecContext(ctx,
			"INSERT INTO Users (username, password) VALUES (@p1, @p2)",
			req.Email, req.Password,
		)

		if err != nil {
			log.Println("❌ DB error:", err)
			span.RecordError(err)

			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		log.Println("✅ User registered")
		span.AddEvent("User registered successfully")

		c.JSON(http.StatusOK, gin.H{"message": "User registered"})
	})
}
