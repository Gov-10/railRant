package main

import "time"

type UploadSchema struct {
	IpAddress   string    `json:"ip_address"`
	TrainPnr    string    `json:"train_pnr"`
	TrainNo     uint8     `json:"train_number"`
	Latitude    string    `json:"latitude"`
	Longitude   string    `json:"longitude"`
	Source      string    `json:"source"`
	Destination string    `json:"destination"`
	TravelDate  time.Time `json:"travel_date"`
	FileName    string    `json:"file_name"`
}

//Memory padding issues to be optimized later
