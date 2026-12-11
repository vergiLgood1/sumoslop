package product

import "time"

// Product is a catalogue item. The field names match the frontend table contract.
type Product struct {
	ID          int64
	PhotoURL    string
	Name        string
	Description string
	Category    string
	Price       int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ListParams filters the catalogue.
type ListParams struct {
	Page       int
	Limit      int
	Categories []string
	Search     string
	Sort       string
}

// Page is one page of products plus the total matching count.
type Page struct {
	Items []Product
	Total int
}
