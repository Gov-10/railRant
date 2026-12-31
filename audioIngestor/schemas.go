package main

import (
	"github.com/google/uuid"
	"time"
)

type UploadSchema struct {
	IpAddress   string    `json:"ip_address"`
	TrainPnr    string    `json:"train_pnr"`
	Latitude    string    `json:"latitude"`
	Longitude   string    `json:"longitude"`
	Source      string    `json:"source"`
	Destination string    `json:"destionation"`
	FileName    string    `json:"file_name"`
	TravelDate  time.Time `json:"travel_date"`
	TrainNo     uint8     `json:"train_number"`
}
type CompleteSchema struct {
	EventId  uuid.UUID `json:"event_id"`
	FileName string    `json:"file_name"`
}
type ComplainUpdateSchema struct {
	EventID uuid.UUID `json:"event_id"`
	Key     string    `json:"access_key"`
}
type StatusSchema struct {
	EventID uuid.UUID `json:"event_id"`
}
