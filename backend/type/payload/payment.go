package payload

// SlipData represents the extracted data from a Thai payment slip
type SlipData struct {
	ReferenceNo   string  `json:"referenceNo"`
	RecipientName string  `json:"recipientName"`
	Amount        float64 `json:"amount"`
}
