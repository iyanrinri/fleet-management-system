package usecase

import (
	"fleet-management-system/internal/model"
	"fleet-management-system/internal/repository"
	"log"
	"math"
)

// default dekat monas
var TargetLatitude = -6.2088
var TargetLongitude = 106.8456
var GeofenceRadiusMeters = 50.0

type LocationUsecase struct {
	Repo              *repository.LocationRepository
	VehicleRepo       *repository.VehicleRepository
	RabbitMQPublisher interface {
		PublishGeofenceEvent(event model.GeofenceEvent) error
	}
}

func NewLocationUsecase(repo *repository.LocationRepository, vehicleRepo *repository.VehicleRepository, publisher interface {
	PublishGeofenceEvent(event model.GeofenceEvent) error
}) *LocationUsecase {
	return &LocationUsecase{
		Repo:              repo,
		VehicleRepo:       vehicleRepo,
		RabbitMQPublisher: publisher,
	}
}

func (u *LocationUsecase) ProcessLocationData(loc model.VehicleLocation) error {
	if err := u.VehicleRepo.UpsertVehicle(loc); err != nil {
		log.Printf("Failed to upsert vehicle info: %v", err)
		return err
	}

	if err := u.Repo.SaveLocation(&loc); err != nil {
		return err
	}

	dist := distance(loc.Latitude, loc.Longitude, TargetLatitude, TargetLongitude)
	log.Printf("Vehicle %s distance from target: %.2f meters", loc.VehicleID, dist)

	if dist <= GeofenceRadiusMeters {
		event := model.GeofenceEvent{
			VehicleID: loc.VehicleID,
			Event:     "geofence_entry",
			Location:  loc,
			Timestamp: loc.Timestamp,
		}

		if err := u.RabbitMQPublisher.PublishGeofenceEvent(event); err != nil {
			log.Printf("Failed to publish geofence event: %v", err)
			return err
		}
		log.Printf("Geofence event triggered for vehicle %s", loc.VehicleID)
	}
	return nil
}

func (u *LocationUsecase) GetLastLocation(vehicleID string) (*model.VehicleLocation, error) {
	return u.Repo.GetLastLocation(vehicleID)
}

func (u *LocationUsecase) GetAllVehicles() ([]model.Vehicle, error) {
	return u.VehicleRepo.GetAllVehicles()
}

func (u *LocationUsecase) GetLocationHistory(vehicleID string, start, end int64) ([]model.VehicleLocation, error) {
	return u.Repo.GetLocationHistory(vehicleID, start, end)
}

// ref: https://gist.github.com/cdipaolo/d3f8db3848278b49db68
func distance(lat1, lon1, lat2, lon2 float64) float64 {
	var la1, lo1, la2, lo2, r float64
	la1 = lat1 * math.Pi / 180
	lo1 = lon1 * math.Pi / 180
	la2 = lat2 * math.Pi / 180
	lo2 = lon2 * math.Pi / 180

	r = 6378100 // Earth radius in METERS

	// calculate
	h := hsin(la2-la1) + math.Cos(la1)*math.Cos(la2)*hsin(lo2-lo1)
	return 2 * r * math.Asin(math.Sqrt(h))
}

func hsin(theta float64) float64 {
	return math.Pow(math.Sin(theta/2), 2)
}
