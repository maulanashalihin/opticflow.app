package models

import "time"

// CreatePatientRequest represents the form data for creating a new patient
type CreatePatientRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
	Notes   string `json:"notes"`
}

// UpdatePatientRequest represents the form data for updating a patient
type UpdatePatientRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
	Notes   string `json:"notes"`
}

// CreatePrescriptionRequest represents the form data for creating a new prescription
type CreatePrescriptionRequest struct {
	SPHOD  string `json:"sph_od"`
	CYLOD  string `json:"cyl_od"`
	AxisOD string `json:"axis_od"`
	PDOD   string `json:"pd_od"`
	SPHOS  string `json:"sph_os"`
	CYLOS  string `json:"cyl_os"`
	AxisOS string `json:"axis_os"`
	PDOS   string `json:"pd_os"`
}

// PrescriptionWithOrder represents a prescription with its linked order info
type PrescriptionWithOrder struct {
	Prescription
	InvoiceNo *string `json:"invoice_no"`
	OrderID   *int64  `json:"order_id"`
}

// PatientDetailResponse represents the full patient detail with history
type PatientDetailResponse struct {
	Patient       Customer                `json:"patient"`
	Prescriptions []PrescriptionWithOrder `json:"prescriptions"`
}

// PatientListItem represents a patient in the list view
type PatientListItem struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Phone         string    `json:"phone"`
	Email         string    `json:"email"`
	Address       string    `json:"address"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
	LoyaltyTier   *string   `json:"loyalty_tier,omitempty"`
	LoyaltyPoints *int      `json:"loyalty_points,omitempty"`
}

// ReminderType represents the type of reminder
type ReminderType string

const (
	ReminderTypeContactLens  ReminderType = "contact_lens"
	ReminderTypePrescription ReminderType = "prescription"
	ReminderTypeWarranty     ReminderType = "warranty"
	ReminderTypeDpReminder   ReminderType = "dp_reminder"
)

// ReminderListItem represents a reminder in the list view
type ReminderListItem struct {
	ID            int64        `json:"id"`
	CustomerID    int64        `json:"customer_id"`
	CustomerName  string       `json:"customer_name"`
	CustomerPhone string       `json:"customer_phone"`
	ReminderType  ReminderType `json:"reminder_type"`
	DueDate       time.Time    `json:"due_date"`
	LastPurchase  string       `json:"last_purchase"`
	InvoiceNo     string       `json:"invoice_no"`
	DaysUntilDue  int          `json:"days_until_due"`
	IsOverdue     bool         `json:"is_overdue"`
}

// ReminderFilter represents filter options for reminders
type ReminderFilter struct {
	Type        string `json:"type"`         // all, contact_lens, prescription, warranty, dp_reminder
	SortBy      string `json:"sort_by"`      // due_date, customer_name
	SortOrder   string `json:"sort_order"`   // asc, desc
	IncludePast bool   `json:"include_past"` // include overdue reminders
}
