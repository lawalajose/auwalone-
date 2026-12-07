package domain

import "time"

type Shipment struct {
	ShipmentID           string
	OriginRegion         string
	DestinationRegion    string
	ShipmentDate         time.Time
	ExpectedDeliveryDate time.Time
	ActualDeliveryDate   time.Time
	ShipmentStatus       string
	Carrier              string
}

type Shipmentt struct {
	ID                   string
	CustomerID           string
	TrackingNumber       string
	Carrier              string
	Origin               string
	Destination          string
	ShipmentDate         time.Time
	ExpectedDeliveryDate time.Time
	ActualDeliveryDate   *time.Time
	Status               string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
