package dto

type CreateRideResponse struct {
	ID         uint    `json:"id"`
	RiderID    uint    `json:"rider_id"`
	DriverID   *uint   `json:"driver_id"`
	Status     string  `json:"status"`
	DistanceKm float64 `json:"distance_km"`
	Fare       float64 `json:"fare"`
}
