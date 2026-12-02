package dto

// CancelRideRequest: who is cancelling comes from the token.
type CancelRideRequest struct {
	Reason string `json:"reason"`
}
