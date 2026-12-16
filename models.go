package mono

import "encoding/json"

// CustomerIdentity is an identity document supplied when creating or
// updating a customer.
type CustomerIdentity struct {
	Type   string `json:"type"`
	Number string `json:"number"`
}

// Customer represents a Mono customer (individual or business).
//
// Fields are decoded defensively: unknown response fields are ignored and
// optional fields are empty when absent.
type Customer struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	FirstName   string `json:"first_name,omitempty"`
	LastName    string `json:"last_name,omitempty"`
	Email       string `json:"email,omitempty"`
	Phone       string `json:"phone,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	Type        string `json:"type,omitempty"`
	Status      string `json:"status,omitempty"`

	IdentificationNo   string `json:"identification_no,omitempty"`
	IdentificationType string `json:"identification_type,omitempty"`
	BVN                string `json:"bvn,omitempty"`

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

// CustomerList is the "data" payload of customer list operations. The live
// API returns a bare JSON array in "data", which UnmarshalJSON decodes into
// Customers; an object with a "customers" field is also accepted.
type CustomerList struct {
	Customers []Customer `json:"customers,omitempty"`
}

// UnmarshalJSON decodes either a bare JSON array of customers or an object
// with a "customers" key.
func (l *CustomerList) UnmarshalJSON(data []byte) error {
	var items []Customer
	if err := json.Unmarshal(data, &items); err == nil {
		l.Customers = items
		return nil
	}
	var wrapped struct {
		Customers []Customer `json:"customers"`
	}
	if err := json.Unmarshal(data, &wrapped); err != nil {
		return err
	}
	l.Customers = wrapped.Customers
	return nil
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
// list operations. The live API returns a bare JSON array in "data", which
// UnmarshalJSON decodes into Transactions; an object with a "transactions"
// field is also accepted.
type CustomerTransactionList struct {
	Transactions []CustomerTransaction `json:"transactions,omitempty"`
}

// UnmarshalJSON decodes either a bare JSON array of transactions or an
// object with a "transactions" key.
func (l *CustomerTransactionList) UnmarshalJSON(data []byte) error {
	var items []CustomerTransaction
	if err := json.Unmarshal(data, &items); err == nil {
		l.Transactions = items
		return nil
	}
	var wrapped struct {
		Transactions []CustomerTransaction `json:"transactions"`
	}
	if err := json.Unmarshal(data, &wrapped); err != nil {
		return err
	}
	l.Transactions = wrapped.Transactions
	return nil
}

// Bank represents a bank or financial institution.
type Bank struct {
	ID           string `json:"id,omitempty"`
	Name         string `json:"name,omitempty"`
	Slug         string `json:"slug,omitempty"`
	ActiveStatus string `json:"active_status,omitempty"`
}
