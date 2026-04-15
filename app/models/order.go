package models

import "time"

type Order struct {
	ID            int64     `json:"id"`
	InvoiceNo     string    `json:"invoice_no"`
	CustomerID    *int64    `json:"customer_id"`
	BranchID      int64     `json:"branch_id"`
	TotalAmount   int64     `json:"total_amount"`
	Discount      int64     `json:"discount"`
	FinalTotal    int64     `json:"final_total"`
	DPAmount      int64     `json:"dp_amount"`
	PaymentStatus string    `json:"payment_status"` // "lunas" | "dp"
	PaymentMethod string    `json:"payment_method"` // "tunai" | "qris" | "transfer"
	LabStatus     string    `json:"lab_status"`     // "MENUNGGU_LAB" | "PROSES_LAB" | "SELESAI"
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type OrderItem struct {
	ID             int64  `json:"id"`
	OrderID        int64  `json:"order_id"`
	BranchID       int64  `json:"branch_id"`
	ItemType       string `json:"item_type"` // "frame" | "lens" | "service"
	ItemID         *int64 `json:"item_id"`
	ItemName       string `json:"item_name"`
	Variant        string `json:"variant"`
	Quantity       int    `json:"quantity"`
	Price          int64  `json:"price"`
	PrescriptionID *int64 `json:"prescription_id"`
}

type Prescription struct {
	ID         int64     `json:"id"`
	CustomerID *int64    `json:"customer_id"`
	BranchID   int64     `json:"branch_id"`
	SPHOD      string    `json:"sph_od"`
	CYLOD      string    `json:"cyl_od"`
	AxisOD     string    `json:"axis_od"`
	PDOD       string    `json:"pd_od"`
	SPHOS      string    `json:"sph_os"`
	CYLOS      string    `json:"cyl_os"`
	AxisOS     string    `json:"axis_os"`
	PDOS       string    `json:"pd_os"`
	CreatedAt  time.Time `json:"created_at"`
}

type Customer struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	Notes     string    `json:"notes"`
	BranchID  int64     `json:"branch_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateOrderRequest struct {
	CustomerID    *int64           `json:"customer_id"`
	Prescription  *PrescriptionDTO `json:"prescription"`
	Items         []OrderItemDTO   `json:"items"`
	Subtotal      int64            `json:"subtotal"`
	Discount      int64            `json:"discount"`
	Total         int64            `json:"total"`
	PaymentType   string           `json:"payment_type"` // "lunas" | "dp"
	DPAmount      int64            `json:"dp_amount"`
	PaymentMethod string           `json:"payment_method"`
	Notes         string           `json:"notes"`
}

type PrescriptionDTO struct {
	OD EyeValuesDTO `json:"od"`
	OS EyeValuesDTO `json:"os"`
}

type EyeValuesDTO struct {
	SPH  string `json:"sph"`
	CYL  string `json:"cyl"`
	Axis string `json:"axis"`
	PD   string `json:"pd"`
}

type OrderItemDTO struct {
	Type     string `json:"type"` // "frame" | "lens" | "service"
	ID       *int64 `json:"id"`
	Name     string `json:"name"`
	Variant  string `json:"variant"`
	Quantity int    `json:"quantity"`
	Price    int64  `json:"price"`
}

type OrderResponse struct {
	ID            int64         `json:"id"`
	InvoiceNo     string        `json:"invoice_no"`
	CustomerID    *int64        `json:"customer_id"`
	TotalAmount   int64         `json:"total_amount"`
	Discount      int64         `json:"discount"`
	FinalTotal    int64         `json:"final_total"`
	DPAmount      int64         `json:"dp_amount"`
	PaymentStatus string        `json:"payment_status"`
	PaymentMethod string        `json:"payment_method"`
	LabStatus     string        `json:"lab_status"`
	Notes         string        `json:"notes"`
	Items         []OrderItem   `json:"items"`
	Prescription  *Prescription `json:"prescription"`
	CreatedAt     time.Time     `json:"created_at"`
}

type CustomerSearchResult struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

type ProductSearchResult struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	SKU   string `json:"sku"`
	Price int64  `json:"price"`
	Stock int    `json:"stock"`
}
