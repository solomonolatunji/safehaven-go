package interfaces

// AccountRecord represents a SafeHaven main account or static sub-account.
type AccountRecord struct {
	ID             string  `json:"_id"`
	AccountNumber  string  `json:"accountNumber"`
	AccountName    string  `json:"accountName"`
	BankCode       string  `json:"bankCode"`
	CurrencyCode   string  `json:"currencyCode"`
	AccountBalance float64 `json:"accountBalance"`
	BookBalance    float64 `json:"bookBalance"`
	Status         string  `json:"status"`
}

// AccountBalanceDetails holds normalized available and book balances for an account.
type AccountBalanceDetails struct {
	AccountID        string  `json:"accountId"`
	AccountNumber    string  `json:"accountNumber"`
	AccountName      string  `json:"accountName"`
	CurrencyCode     string  `json:"currencyCode"`
	AvailableBalance float64 `json:"availableBalance"`
	BookBalance      float64 `json:"bookBalance"`
	Status           string  `json:"status"`
}

// StatementEntry represents a single debit, credit, or reversal entry on an account statement.
type StatementEntry struct {
	ID                string  `json:"_id"`
	IsReversal        bool    `json:"isReversal"`
	IsReversed        bool    `json:"isReversed"`
	CBATransactionID  string  `json:"cbaTransactionId"`
	Client            string  `json:"client"`
	PaymentReference  string  `json:"paymentReference"`
	Type              string  `json:"type"`
	Provider          string  `json:"provider"`
	ProviderChannel   string  `json:"providerChannel"`
	PaymentServices   string  `json:"paymentServices"`
	Narration         string  `json:"narration"`
	Amount            float64 `json:"amount"`
	RunningBalance    float64 `json:"runningBalance"`
	Fees              float64 `json:"fees"`
	Status            string  `json:"status"`
	ReversalReference string  `json:"reversalReference"`
	TransactionDate   string  `json:"transactionDate"`
	ValueDate         string  `json:"valueDate"`
	CreatedAt         string  `json:"createdAt"`
}

// Reversed reports whether this statement entry is a reversal or has been reversed.
func (e StatementEntry) Reversed() bool { return e.IsReversal || e.IsReversed }
