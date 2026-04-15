package models

import "time"

// Frame represents an eyeglass frame product
type Frame struct {
	ID        int64     `json:"id"`
	Brand     string    `json:"brand"`
	Model     string    `json:"model"`
	Color     string    `json:"color"`
	Price     int64     `json:"price"`
	Stock     int       `json:"stock"`
	BranchID  int64     `json:"branch_id"`
	Images    []string  `json:"images"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Lens represents a lens type product
type Lens struct {
	ID        int64     `json:"id"`
	Brand     string    `json:"brand"`
	LensType  string    `json:"lens_type"`
	BasePrice int64     `json:"base_price"`
	BranchID  int64     `json:"branch_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LensVariant represents a specific SPH/CYL combination for a lens
type LensVariant struct {
	ID     int64   `json:"id"`
	LensID int64   `json:"lens_id"`
	SPH    float64 `json:"sph"`
	CYL    float64 `json:"cyl"`
	Stock  int     `json:"stock"`
}

// CreateFrameRequest represents the form data for creating a frame
type CreateFrameRequest struct {
	Brand  string   `json:"brand"`
	Model  string   `json:"model"`
	Color  string   `json:"color"`
	Price  int64    `json:"price"`
	Stock  int      `json:"stock"`
	Images []string `json:"images"`
}

// UpdateFrameRequest represents the form data for updating a frame
type UpdateFrameRequest struct {
	Brand  string   `json:"brand"`
	Model  string   `json:"model"`
	Color  string   `json:"color"`
	Price  int64    `json:"price"`
	Stock  int      `json:"stock"`
	Images []string `json:"images"`
}

// CreateLensRequest represents the form data for creating a lens type
type CreateLensRequest struct {
	Brand     string `json:"brand"`
	LensType  string `json:"lens_type"`
	BasePrice int64  `json:"base_price"`
}

// UpdateLensRequest represents the form data for updating a lens type
type UpdateLensRequest struct {
	Brand     string `json:"brand"`
	LensType  string `json:"lens_type"`
	BasePrice int64  `json:"base_price"`
}

// UpdateLensVariantsRequest represents the form data for updating lens variants
type UpdateLensVariantsRequest struct {
	Variants []LensVariantDTO `json:"variants"`
}

// LensVariantDTO represents a single variant in the update request
type LensVariantDTO struct {
	SPH   float64 `json:"sph"`
	CYL   float64 `json:"cyl"`
	Stock int     `json:"stock"`
}

// FrameListItem represents a frame in the list view
type FrameListItem struct {
	ID        int64     `json:"id"`
	Brand     string    `json:"brand"`
	Model     string    `json:"model"`
	Color     string    `json:"color"`
	Price     int64     `json:"price"`
	Stock     int       `json:"stock"`
	Images    []string  `json:"images"`
	CreatedAt time.Time `json:"created_at"`
}

// LensListItem represents a lens type in the list view
type LensListItem struct {
	ID        int64     `json:"id"`
	Brand     string    `json:"brand"`
	LensType  string    `json:"lens_type"`
	BasePrice int64     `json:"base_price"`
	CreatedAt time.Time `json:"created_at"`
}

// StockAlert represents a low stock alert item
type StockAlert struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"` // "frame" or "lens"
	Name      string    `json:"name"`
	Brand     string    `json:"brand"`
	Model     string    `json:"model"`
	Color     string    `json:"color,omitempty"`
	Price     int64     `json:"price,omitempty"`
	Stock     int       `json:"stock"`
	Threshold int       `json:"threshold"`
	Status    string    `json:"status"` // "critical" (0) or "low" (<= threshold)
	CreatedAt time.Time `json:"created_at,omitempty"`
}
