package dto

import "time"

type GetRideResponse struct {
	ID                   uint       `json:"id"`
	RiderID              uint       `json:"rider_id"`
	DriverID             *uint      `json:"driver_id"`
	Status               string     `json:"status"`
	PickupLatitude       float64    `json:"pickup_latitude"`
	PickupLongitude      float64    `json:"pickup_longitude"`
	DestinationLatitude  float64    `json:"destination_latitude"`
	DestinationLongitude float64    `json:"destination_longitude"`
	DistanceKm           float64    `json:"distance_km"`
	EstimatedFare        float64    `json:"estimated_fare"`
	FinalFare            *float64   `json:"final_fare"`
	CancelReason         string     `json:"cancel_reason,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	AssignedAt           *time.Time `json:"assigned_at,omitempty"`
	ArrivedAt            *time.Time `json:"arrived_at,omitempty"`
	StartedAt            *time.Time `json:"started_at,omitempty"`
	CompletedAt          *time.Time `json:"completed_at,omitempty"`
	CancelledAt          *time.Time `json:"cancelled_at,omitempty"`
}
