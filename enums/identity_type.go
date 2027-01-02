package enums

// IdentityType specifies the identity document or check type sent to /identity/v2.
type IdentityType string

const (
	// IdentityBVN verifies a Bank Verification Number via OTP.
	IdentityBVN IdentityType = "BVN"
	// IdentityNIN verifies a National Identification Number via OTP.
	IdentityNIN IdentityType = "NIN"
	// IdentityVNIN verifies a virtual National Identification Number.
	IdentityVNIN IdentityType = "vNIN"
	// IdentityVID references an existing verified identity ID (e.g. corporate sub-accounts).
	IdentityVID IdentityType = "vID"
	// IdentityBVNUSSD verifies a BVN via USSD flow.
	IdentityBVNUSSD IdentityType = "BVNUSSD"
	// IdentityCreditCheck triggers a credit bureau check for an 11-digit BVN or NIN.
	IdentityCreditCheck IdentityType = "CREDITCHECK"
)

// CreditCheckProvider selects the credit bureau used by CREDITCHECK requests.
type CreditCheckProvider string

const (
	// CreditProviderFirstCentral queries FirstCentral Credit Bureau.
	CreditProviderFirstCentral CreditCheckProvider = "firstCentral"
	// CreditProviderCreditRegistry queries CreditRegistry Bureau.
	CreditProviderCreditRegistry CreditCheckProvider = "creditRegistry"
)
