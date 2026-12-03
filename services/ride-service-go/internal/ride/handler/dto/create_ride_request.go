package dto

type CreateRideRequest struct {
	// Set from the access token, never from the request body.
	RiderID uint `json:"-"`

	PickupLatitude float64 `json:"pickup_latitude"`

	PickupLongitude float64 `json:"pickup_longitude"`

	DestinationLatitude float64 `json:"destination_latitude"`

	DestinationLongitude float64 `json:"destination_longitude"`
}
