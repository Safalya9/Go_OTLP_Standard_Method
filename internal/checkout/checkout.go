package checkout

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
)

func RegisterCheckoutRoutes(r *gin.Engine, db *sql.DB) {

	r.POST("/checkout", func(c *gin.Context) {

		tracer := otel.Tracer("checkout-handler")
		ctx, span := tracer.Start(c.Request.Context(), "Checkout Flow")
		defer span.End()

		log.Println("🔹 /checkout called")
		span.AddEvent("Checkout API called")

		var req struct {
			BookingID int `json:"bookingId"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			log.Println("❌ Invalid checkout:", err)
			span.RecordError(err)

			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		span.AddEvent("Checkout request validated")

		_, err := db.ExecContext(ctx,
			"UPDATE Bookings SET status='done' WHERE id=@p1",
			req.BookingID,
		)

		if err != nil {
			log.Println("❌ Checkout DB error:", err)
			span.RecordError(err)

			c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
			return
		}

		log.Println("✅ Checkout successful")
		span.AddEvent("Checkout completed")

		c.JSON(http.StatusOK, gin.H{"message": "Checkout successful"})
	})
}
