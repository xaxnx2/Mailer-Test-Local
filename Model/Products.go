package model

type Product struct {
	Book_id      int     `json:"book_id"`
	Name         string  `json:"name"`
	ISBN         string  `json:"isbn"`
	Availability string  `json:"availability"`
	Rental_costs float64 `json:"rental_costs"`
	Category     string  `json:"category"`
}
