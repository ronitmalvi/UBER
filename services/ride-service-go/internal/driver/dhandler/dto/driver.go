package dto

type UpdateDriverLocationRequest struct {
	Latitude  float64 `json:"latitude" binding:"required"` //The DTO simply represents the incoming HTTP request.
	Longitude float64 `json:"longitude" binding:"required"`
}

type CreateDriverRequest struct {
	Name          string `json:"name" binding:"required"`
	Phone         string `json:"phone" binding:"required"`
	LicenseNumber string `json:"license_number" binding:"required"`
	VehicleNumber string `json:"vehicle_number" binding:"required"`
	VehicleType   string `json:"vehicle_type" binding:"required"`
}
type NearbyDriversRequest struct {
	Latitude  float64 `json:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
	RadiusKm  float64 `json:"radius_km" binding:"required"`
}

type DriverResponse struct {
	ID            uint   `json:"id"`
	UserID        *uint  `json:"user_id"`
	Name          string `json:"name"`
	Phone         string `json:"phone"`
	LicenseNumber string `json:"license_number"`
	VehicleNumber string `json:"vehicle_number"`
	VehicleType   string `json:"vehicle_type"`
	IsOnline      bool   `json:"is_online"`
	IsAvailable   bool   `json:"is_available"`
}

// PublicDriverResponse is what riders may see about any driver.
type PublicDriverResponse struct {
	ID            uint   `json:"id"`
	Name          string `json:"name"`
	VehicleNumber string `json:"vehicle_number"`
	VehicleType   string `json:"vehicle_type"`
}
