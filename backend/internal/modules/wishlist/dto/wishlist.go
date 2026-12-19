package dto

// AddWishlistRequest adds a product to the authenticated member wishlist.
type AddWishlistRequest struct {
	ProductID string `json:"product_id" binding:"required"`
}

// WishlistItemResponse is a saved product card.
type WishlistItemResponse struct {
	ProductID    string `json:"product_id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Brand        string `json:"brand"`
	MinPrice     int64  `json:"min_price"`
	MaxPrice     int64  `json:"max_price"`
	TotalStock   int    `json:"total_stock"`
	PrimaryImage string `json:"primary_image"`
	CreatedAt    string `json:"created_at"`
}
