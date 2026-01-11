package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type VehicleLocation struct {
	VehicleID    string  `json:"vehicle_id"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Timestamp    int64   `json:"timestamp"`
	Name         string  `json:"name,omitempty"`
	Type         string  `json:"type,omitempty"`
	LicensePlate string  `json:"license_plate,omitempty"`
}

func main() {
	opts := mqtt.NewClientOptions()
	opts.AddBroker("tcp://localhost:1883")
	var vehicleID, vehicleName, vehicleType, licensePlate string
	// untuk ambil flags/args parameter CLI
	flag.StringVar(&vehicleID, "id", "B1234XYZ", "Vehicle ID")
	flag.StringVar(&vehicleName, "name", "Toyota Avanza", "Vehicle Name")
	flag.StringVar(&vehicleType, "type", "Car", "Vehicle Type")
	flag.StringVar(&licensePlate, "plate", "B 1234 XYZ", "License Plate")
	flag.Parse()

	// harus set client ID
	opts.SetClientID(fmt.Sprintf("mock-publisher-%s", vehicleID))

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {

		panic(token.Error())
	}
	fmt.Println("Connected to MQTT broker")

	// anggap start AGAK JAUH dari Monas (misal sekitar 120m)
	// Target Monas: -6.2088, 106.8456
	lat := -6.2078 // beda 0.001 derajat (sekitar 110-120m ke Utara)
	lon := 106.8456

	targetLat := -6.2088
	// targetLon := 106.8456

	for {
		// Bergerak MENDEKAT ke Monas
		// Kita kurangi selisih lat dengan target
		if lat > targetLat {
			lat -= 0.00005 // bergerak ke selatan ~5 meter per step
		}

		// Tambahkan sedikit noise/jitter supaya tidak lurus banget
		lat += (rand.Float64() - 0.5) * 0.00001
		lon += (rand.Float64() - 0.5) * 0.00001

		loc := VehicleLocation{
			VehicleID:    vehicleID,
			Latitude:     lat,
			Longitude:    lon,
			Timestamp:    time.Now().Unix(),
			Name:         vehicleName,
			Type:         vehicleType,
			LicensePlate: licensePlate,
		}

		payload, _ := json.Marshal(loc)
		topic := fmt.Sprintf("/fleet/vehicle/%s/location", vehicleID)

		token := client.Publish(topic, 0, false, payload)
		token.Wait()

		fmt.Printf("Published to %s: %s\n", topic, payload)

		time.Sleep(2 * time.Second)
	}
}
