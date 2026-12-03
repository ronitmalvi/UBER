package dto

type NearbyDriver struct {
	DriverID  uint    `json:"driver_id"`
	Distance  float64 `json:"distance_km"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
