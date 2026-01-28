package booking

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
)

func RegisterBookingRoutes(r *gin.Engine, db *sql.DB) {

	r.POST("/booking", func(c *gin.Context) {

		tracer := otel.Tracer("booking-handler")
		ctx, span := tracer.Start(c.Request.Context(), "Booking Flow")
		defer span.End()

		log.Println("🔹 /booking called")
		span.AddEvent("Booking API called")

		var req struct {
			UserID int    `json:"userId"`
			Item   string `json:"item"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			log.Println("❌ Invalid booking:", err)
			span.RecordError(err)

			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		span.AddEvent("Booking data validated")

		_, err := db.ExecContext(ctx,
			"INSERT INTO Bookings (userId, item) VALUES (@p1, @p2)",
			req.UserID, req.Item,
		)

		if err != nil {
			log.Println("❌ DB INSERT error:", err)
			span.RecordError(err)

			c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
			return
		}

		log.Println("✅ Booking created")
		span.AddEvent("Booking created successfully")

		c.JSON(http.StatusOK, gin.H{
			"message": "Booking created",
			"data":    req,
		})
	})
}
