package model

type VehicleLocation struct {
	VehicleID string  `json:"vehicle_id" db:"vehicle_id"`
	Latitude  float64 `json:"latitude" db:"latitude"`
	Longitude float64 `json:"longitude" db:"longitude"`
	Timestamp int64   `json:"timestamp" db:"timestamp"`
	// Extra metadata untuk event mqtt
	Name         string `json:"name,omitempty" db:"-"`
	Type         string `json:"type,omitempty" db:"-"`
	LicensePlate string `json:"license_plate,omitempty" db:"-"`
}

type GeofenceEvent struct {
	VehicleID string          `json:"vehicle_id"`
	Event     string          `json:"event"`
	Location  VehicleLocation `json:"location"`
	Timestamp int64           `json:"timestamp"`
}
