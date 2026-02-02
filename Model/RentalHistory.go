package model

import "time"

type RentalHistory struct {
	History_id  int       `json:"history_id"`
	User_id     int       `json:"user_id"`
	Product_id  int       `json:"product_id"`
	Rental_cost float64   `json:"rental_cost"`
	Rented_at   time.Time `json:"rented_at"`
	Return_at   time.Time `json:"return_at"`
}
