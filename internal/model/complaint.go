package model

type ComplaintCategory struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ComplaintUser struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	HouseNumber string `json:"house_number"`
}

type StatusChangedBy struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type ResponseUser struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type Complaint struct {
	ID         int64             `json:"id"`
	UserID     int64             `json:"user_id"`
	CategoryID int64             `json:"category_id"`
	Title      string            `json:"title"`
	Body       string            `json:"body"`
	Status     string            `json:"status"`
	Category   ComplaintCategory `json:"category"`
	User       ComplaintUser     `json:"user"`
	CreatedAt  string            `json:"created_at"`
	UpdatedAt  string            `json:"updated_at"`
}

type ComplaintStatusHistory struct {
	ID          int64           `json:"id"`
	ComplaintID int64           `json:"complaint_id"`
	FromStatus  *string         `json:"from_status"`
	ToStatus    string          `json:"to_status"`
	ChangedBy   StatusChangedBy `json:"changed_by"`
	CreatedAt   string          `json:"created_at"`
}

type ComplaintDetail struct {
	Complaint
	StatusHistories []ComplaintStatusHistory `json:"status_histories"`
}

type ComplaintResponse struct {
	ID          int64        `json:"id"`
	ComplaintID int64        `json:"complaint_id"`
	UserID      int64        `json:"user_id"`
	Message     string       `json:"message"`
	User        ResponseUser `json:"user"`
	CreatedAt   string       `json:"created_at"`
}

type CreateComplaintRequest struct {
	CategoryID int64  `json:"category_id"`
	Title      string `json:"title"`
	Body       string `json:"body"`
}

type UpdateComplaintRequest struct {
	CategoryID *int64  `json:"category_id,omitempty"`
	Title      *string `json:"title,omitempty"`
	Body       *string `json:"body,omitempty"`
}

type ComplaintListFilter struct {
	Page       int
	PerPage    int
	UserID     *int64
	Status     string
	CategoryID *int64
	Query      string
}

type UpdateComplaintStatusRequest struct {
	Status string `json:"status"`
}

type CreateComplaintResponseRequest struct {
	Message string `json:"message"`
}
