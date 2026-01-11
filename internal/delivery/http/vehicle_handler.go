package http_delivery

import (
	"fleet-management-system/internal/model"

	"github.com/gofiber/fiber/v2"
)

// In a real scenario, this would potentially have its own handler struct
func (h *LocationHandler) GetAllVehicles(c *fiber.Ctx) error {
	vehicles, err := h.Usecase.GetAllVehicles()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if vehicles == nil {
		vehicles = []model.Vehicle{}
	}
	return c.JSON(vehicles)
}
