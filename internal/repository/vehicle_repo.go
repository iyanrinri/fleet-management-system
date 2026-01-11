package repository

import (
	"database/sql"
	"fleet-management-system/internal/model"
)

type VehicleRepository struct {
	DB *sql.DB
}

func NewVehicleRepository(db *sql.DB) *VehicleRepository {
	return &VehicleRepository{DB: db}
}

func (r *VehicleRepository) InitSchema() error {
	query := `
	CREATE TABLE IF NOT EXISTS vehicles (
		id SERIAL PRIMARY KEY,
		vehicle_id VARCHAR(50) NOT NULL UNIQUE,
		name VARCHAR(100),
		type VARCHAR(50),
		license_plate VARCHAR(20),
		status VARCHAR(20) DEFAULT 'offline'
	);
	`
	_, err := r.DB.Exec(query)
	return err
}

func (r *VehicleRepository) UpsertVehicle(loc model.VehicleLocation) error {
	_, err := r.DB.Exec(`
		INSERT INTO vehicles (vehicle_id, name, type, license_plate, status) 
		VALUES ($1, $2, $3, $4, 'online') 
		ON CONFLICT (vehicle_id) 
		DO UPDATE SET 
			status = 'online',
			name = COALESCE(NULLIF($2, ''), vehicles.name),
			type = COALESCE(NULLIF($3, ''), vehicles.type),
			license_plate = COALESCE(NULLIF($4, ''), vehicles.license_plate)
	`, loc.VehicleID, loc.Name, loc.Type, loc.LicensePlate)
	return err
}

func (r *VehicleRepository) GetAllVehicles() ([]model.Vehicle, error) {
	query := `SELECT id, vehicle_id, COALESCE(name, ''), COALESCE(type, ''), COALESCE(license_plate, ''), status FROM vehicles ORDER BY vehicle_id`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vehicles []model.Vehicle
	for rows.Next() {
		var v model.Vehicle
		if err := rows.Scan(&v.ID, &v.VehicleID, &v.Name, &v.Type, &v.LicensePlate, &v.Status); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, v)
	}
	return vehicles, nil
}
