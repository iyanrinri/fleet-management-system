package model

type Vehicle struct {
	ID           int    `json:"id" db:"id"`
	VehicleID    string `json:"vehicle_id" db:"vehicle_id"`
	Name         string `json:"name" db:"name"`
	Type         string `json:"type" db:"type"`
	LicensePlate string `json:"license_plate" db:"license_plate"`
	Status       string `json:"status" db:"status"`
}
