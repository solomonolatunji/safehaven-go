package interfaces

// USSDReferenceRequest is the payload for creating a USSD payment reference.
type USSDReferenceRequest struct {
	Amount            string            `json:"amount"`
	MerchantName      string            `json:"merchantName"`
	USSDBankCode      string            `json:"ussdBankCode"`
	CallbackURL       string            `json:"callbackUrl"`
	SettlementAccount SettlementAccount `json:"settlementAccount"`
}
