package http_delivery

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App, handler *LocationHandler) {
	// Vehicles
	app.Get("/vehicles", handler.GetAllVehicles)

	// Location
	app.Get("/vehicles/:vehicle_id/location", handler.GetLastLocation)
	app.Get("/vehicles/:vehicle_id/history", handler.GetLocationHistory)
}
