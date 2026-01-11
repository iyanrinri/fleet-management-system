package http_delivery

import (
	"fleet-management-system/internal/model"
	"fleet-management-system/internal/usecase"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type LocationHandler struct {
	Usecase *usecase.LocationUsecase
}

func NewLocationHandler(uc *usecase.LocationUsecase) *LocationHandler {
	return &LocationHandler{Usecase: uc}
}

func (h *LocationHandler) GetLastLocation(c *fiber.Ctx) error {
	vehicleID := c.Params("vehicle_id")
	loc, err := h.Usecase.GetLastLocation(vehicleID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if loc == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Location not found"})
	}
	return c.JSON(loc)
}

func (h *LocationHandler) GetLocationHistory(c *fiber.Ctx) error {
	vehicleID := c.Params("vehicle_id")
	startStr := c.Query("start")
	endStr := c.Query("end")

	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid start timestamp"})
	}
	end, err2 := strconv.ParseInt(endStr, 10, 64)
	if err2 != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid end timestamp"})
	}

	history, err := h.Usecase.GetLocationHistory(vehicleID, start, end)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if history == nil {
		history = []model.VehicleLocation{}
		return c.JSON(history)
	}

	return c.JSON(history)
}
