package models

// DTOs for request/response

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UpdateProfileRequest struct {
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
}

type UserResponse struct {
	ID            int64    `json:"id"`
	Email         string   `json:"email"`
	Name          string   `json:"name"`
	Avatar        string   `json:"avatar"`
	Role          UserRole `json:"role"`
	EmailVerified bool     `json:"email_verified"`
}

func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:            u.ID,
		Email:         u.Email,
		Name:          u.Name,
		Avatar:        u.Avatar,
		Role:          u.Role,
		EmailVerified: u.EmailVerified,
	}
}

// Lab Tracking DTOs
type LabOrderDTO struct {
	ID            int64  `json:"id"`
	InvoiceNo     string `json:"invoice_no"`
	LabStatus     string `json:"lab_status"`
	TotalAmount   int64  `json:"total_amount"`
	FinalTotal    int64  `json:"final_total"`
	CreatedAt     string `json:"created_at"`
	CustomerName  string `json:"customer_name"`
	CustomerPhone string `json:"customer_phone"`
}

type LabOrderDetailDTO struct {
	ID              int64          `json:"id"`
	InvoiceNo       string         `json:"invoice_no"`
	CustomerID      int64          `json:"customer_id"`
	TotalAmount     int64          `json:"total_amount"`
	Discount        int64          `json:"discount"`
	FinalTotal      int64          `json:"final_total"`
	DPAmount        int64          `json:"dp_amount"`
	PaymentStatus   string         `json:"payment_status"`
	PaymentMethod   string         `json:"payment_method"`
	LabStatus       string         `json:"lab_status"`
	Notes           string         `json:"notes"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       string         `json:"updated_at"`
	CustomerName    string         `json:"customer_name"`
	CustomerPhone   string         `json:"customer_phone"`
	CustomerEmail   string         `json:"customer_email"`
	CustomerAddress string         `json:"customer_address"`
	Items           []OrderItemDTO `json:"items"`
}

// PageProps for Inertia rendering
type PageProps struct {
	Error        string      `json:"error,omitempty"`
	Orders       interface{} `json:"orders,omitempty"`
	Order        interface{} `json:"order,omitempty"`
	StatusFilter string      `json:"status_filter,omitempty"`
	SearchQuery  string      `json:"search_query,omitempty"`
}
