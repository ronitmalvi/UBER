package model

import "gorm.io/gorm"

type Driver struct {
	gorm.Model

	// UserID links the profile to the user-auth account (role DRIVER).
	// Nullable so driver rows created before auth existed still load.
	UserID *uint `gorm:"uniqueIndex"`

	Name string

	Phone string

	LicenseNumber string

	VehicleNumber string

	VehicleType string

	IsOnline bool

	IsAvailable bool
}
