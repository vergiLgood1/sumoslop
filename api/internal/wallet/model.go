package wallet

import "time"

// Balance is the current spendable amount for one wallet.
type Balance struct {
	Amount   int64
	Currency string
}

// Transaction is one ledger entry.
type Transaction struct {
	ID        int64
	Amount    int64
	Kind      string
	RefType   *string
	RefID     *string
	CreatedAt time.Time
}

// ListParams filters a transaction page.
type ListParams struct {
	Page  int
	Limit int
	Kind  string
}

// Page is one page of ledger entries plus the total matching count.
type Page struct {
	Items []Transaction
	Total int
}
