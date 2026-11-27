package mono

// Customer represents a Mono customer (individual or business).
//
// Fields are decoded defensively: unknown response fields are ignored and
// optional fields are empty when absent.
type Customer struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Email       string `json:"email,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	Type        string `json:"type,omitempty"`
	Status      string `json:"status,omitempty"`

	// Business customer fields.
	BusinessName string `json:"business_name,omitempty"`
	RCNumber     string `json:"rc_number,omitempty"`

	// Address fields.
	Address string `json:"address,omitempty"`
	State   string `json:"state,omitempty"`
	City    string `json:"city,omitempty"`
	LGA     string `json:"lga,omitempty"`

	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// CustomerList is the "data" payload of customer list operations.
type CustomerList struct {
	Customers []Customer `json:"customers,omitempty"`
}

// CustomerTransaction represents a customer transaction.
type CustomerTransaction struct {
	ID        string `json:"id,omitempty"`
	Reference string `json:"reference,omitempty"`
	Amount    int    `json:"amount,omitempty"`
	Currency  string `json:"currency,omitempty"`
	Narration string `json:"narration,omitempty"`
	Status    string `json:"status,omitempty"`
	Type      string `json:"type,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

// CustomerTransactionList is the "data" payload of customer transaction
// list operations.
type CustomerTransactionList struct {
	Transactions []CustomerTransaction `json:"transactions,omitempty"`
}

// Bank represents a bank or financial institution.
type Bank struct {
	ID           string `json:"id,omitempty"`
	Name         string `json:"name,omitempty"`
	Slug         string `json:"slug,omitempty"`
	ActiveStatus string `json:"active_status,omitempty"`
}
