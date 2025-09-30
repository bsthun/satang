package payload

import "time"

// SlipData represents the extracted data from a thai payment slip
type SlipData struct {
	ReferenceNo     string     `json:"referenceNo"`
	RecipientName   string     `json:"recipientName"`
	Amount          float64    `json:"amount"`
	TransactionTime *time.Time `json:"transactionTime,omitempty"`
	FromAccountNo   *string    `json:"fromAccountNo,omitempty"`
	FromAccountName *string    `json:"fromAccountName,omitempty"`
	ToAccountNo     *string    `json:"toAccountNo,omitempty"`
	TransactionType *string    `json:"transactionType,omitempty"`
}

// PaymentProcessResult represents the result of processing a payment
type PaymentProcessResult struct {
	PaymentDetected    *PaymentDetectedInfo `json:"paymentDetected"`
	TotalPayments      *TotalPaymentsInfo   `json:"totalPayments"`
	RemainingBalance   float64              `json:"remainingBalance"`
	RecentTransactions []TransactionInfo    `json:"recentTransactions"`
}

// PaymentDetectedInfo contains information about the detected payment
type PaymentDetectedInfo struct {
	Amount          float64    `json:"amount"`
	Timestamp       *time.Time `json:"timestamp,omitempty"`
	RecipientName   string     `json:"recipientName"`
	ReferenceNo     string     `json:"referenceNo"`
	FromAccountNo   *string    `json:"fromAccountNo,omitempty"`
	FromAccountName *string    `json:"fromAccountName,omitempty"`
}

// TotalPaymentsInfo contains information about total payments to the biller
type TotalPaymentsInfo struct {
	Count  int     `json:"count"`
	Amount float64 `json:"amount"`
}

// TransactionInfo represents a single transaction between users
type TransactionInfo struct {
	Id          uint64    `json:"id"`
	Amount      float64   `json:"amount"`
	ReferenceNo string    `json:"referenceNo"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	IsJustDone  bool      `json:"isJustDone"`
	UsageAmount float64   `json:"usageAmount,omitempty"`
}

// RecurringSnapResult represents the result of creating a recurring snap with payment processing
type RecurringSnapResult struct {
	RoundId            uint64             `json:"roundId"`
	RecurringName      string             `json:"recurringName"`
	TotalAmount        float64            `json:"totalAmount"`
	RecipientCount     int                `json:"recipientCount"`
	ProcessedPayments  []RecipientPayment `json:"processedPayments"`
	RemainingBalance   float64            `json:"remainingBalance"`
	RecentTransactions []TransactionInfo  `json:"recentTransactions"`
}

// RecipientPayment represents payment processing for a specific recipient
type RecipientPayment struct {
	RecipientName string  `json:"recipientName"`
	Amount        float64 `json:"amount"`
	PaidAmount    float64 `json:"paidAmount"`
	Status        string  `json:"status"`
	IsFullyPaid   bool    `json:"isFullyPaid"`
}
