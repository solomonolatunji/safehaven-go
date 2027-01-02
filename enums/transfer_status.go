package enums

// TransferStatus is the normalized lifecycle status of a SafeHaven transfer.
type TransferStatus string

const (
	// TransferStatusSuccess indicates the transfer settled successfully.
	TransferStatusSuccess TransferStatus = "SUCCESS"
	// TransferStatusFailed indicates the transfer failed or was reversed.
	TransferStatusFailed TransferStatus = "FAILED"
	// TransferStatusPending indicates the transfer is still processing.
	TransferStatusPending TransferStatus = "PENDING"
)
