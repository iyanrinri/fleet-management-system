package repository

import (
	"database/sql"
	"fleet-management-system/internal/model"
)

type LocationRepository struct {
	DB *sql.DB
}

func NewLocationRepository(db *sql.DB) *LocationRepository {
	return &LocationRepository{DB: db}
}

func (r *LocationRepository) InitSchema() error {
	query := `
	CREATE TABLE IF NOT EXISTS vehicle_locations (
		id SERIAL PRIMARY KEY,
		vehicle_id VARCHAR(50) NOT NULL,
		latitude DOUBLE PRECISION NOT NULL,
		longitude DOUBLE PRECISION NOT NULL,
		timestamp BIGINT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_vehicle_id ON vehicle_locations(vehicle_id);
	`
	_, err := r.DB.Exec(query)
	return err
}

func (r *LocationRepository) SaveLocation(loc *model.VehicleLocation) error {
	query := `INSERT INTO vehicle_locations (vehicle_id, latitude, longitude, timestamp) VALUES ($1, $2, $3, $4)`
	_, err := r.DB.Exec(query, loc.VehicleID, loc.Latitude, loc.Longitude, loc.Timestamp)
	return err
}

func (r *LocationRepository) GetLastLocation(vehicleID string) (*model.VehicleLocation, error) {
	query := `SELECT vehicle_id, latitude, longitude, timestamp FROM vehicle_locations WHERE vehicle_id = $1 ORDER BY timestamp DESC LIMIT 1`
	row := r.DB.QueryRow(query, vehicleID)

	var loc model.VehicleLocation
	if err := row.Scan(&loc.VehicleID, &loc.Latitude, &loc.Longitude, &loc.Timestamp); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &loc, nil
}

func (r *LocationRepository) GetLocationHistory(vehicleID string, start, end int64) ([]model.VehicleLocation, error) {
	query := `SELECT vehicle_id, latitude, longitude, timestamp FROM vehicle_locations WHERE vehicle_id = $1 AND timestamp BETWEEN $2 AND $3 ORDER BY timestamp DESC`
	rows, err := r.DB.Query(query, vehicleID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []model.VehicleLocation
	for rows.Next() {
		var loc model.VehicleLocation
		if err := rows.Scan(&loc.VehicleID, &loc.Latitude, &loc.Longitude, &loc.Timestamp); err != nil {
			return nil, err
		}
		history = append(history, loc)
	}
	return history, nil
}
