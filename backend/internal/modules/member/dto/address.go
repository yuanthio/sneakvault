package dto

// CreateAddressRequest creates a shipping address for the authenticated member.
type CreateAddressRequest struct {
	RecipientName string `json:"recipient_name" binding:"required,min=2,max=100"`
	Phone         string `json:"phone" binding:"required,min=8,max=20"`
	StreetAddress string `json:"street_address" binding:"required,min=5,max=255"`
	City          string `json:"city" binding:"required,min=2,max=100"`
	PostalCode    string `json:"postal_code" binding:"required,min=3,max=20"`
	IsDefault     *bool  `json:"is_default"`
}

// UpdateAddressRequest replaces the fields of an owned shipping address.
type UpdateAddressRequest struct {
	RecipientName string `json:"recipient_name" binding:"required,min=2,max=100"`
	Phone         string `json:"phone" binding:"required,min=8,max=20"`
	StreetAddress string `json:"street_address" binding:"required,min=5,max=255"`
	City          string `json:"city" binding:"required,min=2,max=100"`
	PostalCode    string `json:"postal_code" binding:"required,min=3,max=20"`
	IsDefault     *bool  `json:"is_default"`
}

// AddressResponse is the API projection of a shipping address.
type AddressResponse struct {
	ID            string `json:"id"`
	RecipientName string `json:"recipient_name"`
	Phone         string `json:"phone"`
	StreetAddress string `json:"street_address"`
	City          string `json:"city"`
	PostalCode    string `json:"postal_code"`
	IsDefault     bool   `json:"is_default"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}
