package enums

// AmountControl determines how a dynamic virtual account validates incoming payment amounts.
type AmountControl string

const (
	// AmountControlFixed requires the exact configured amount.
	AmountControlFixed AmountControl = "Fixed"
	// AmountControlOverPayment allows payments equal to or greater than the configured amount.
	AmountControlOverPayment AmountControl = "OverPayment"
	// AmountControlUnderPayment allows payments equal to or less than the configured amount.
	AmountControlUnderPayment AmountControl = "UnderPayment"
)
