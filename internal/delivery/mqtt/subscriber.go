package mqtt_delivery

import (
	"encoding/json"
	"fleet-management-system/internal/model"
	"fleet-management-system/internal/usecase"
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type Subscriber struct {
	Client  mqtt.Client
	Usecase *usecase.LocationUsecase
}

func NewSubscriber(broker string, uc *usecase.LocationUsecase) *Subscriber {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(broker)
	opts.SetClientID("fleet-backend-subscriber")

	sub := &Subscriber{Usecase: uc}

	opts.SetDefaultPublishHandler(sub.messageHandler)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("Error connecting to MQTT: %v", token.Error())
	}

	sub.Client = client
	return sub
}

func (s *Subscriber) Subscribe() {
	token2 := s.Client.Subscribe("/fleet/vehicle/+/location", 0, nil)
	token2.Wait()
	log.Printf("Subscribed to topic: /fleet/vehicle/+/location")
}

func (s *Subscriber) messageHandler(client mqtt.Client, msg mqtt.Message) {
	payload := msg.Payload()
	log.Printf("Received message: %s from topic: %s", payload, msg.Topic())

	var loc model.VehicleLocation
	if err := json.Unmarshal(payload, &loc); err != nil {
		log.Printf("Error decoding JSON: %v", err)
		return
	}
	if err := s.Usecase.ProcessLocationData(loc); err != nil {
		log.Printf("Error processing location data: %v", err)
	}
}
