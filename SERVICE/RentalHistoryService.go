package service

import (
	model "GC3/Model"
	"errors"
	"fmt"
	"time"
)

func (s *MysqlServ) CreateRentalHistory(u model.RentalHistory) error {

	// a := model.Product{
	// 	Name:         u.Name,
	// 	ISBN:         u.ISBN,
	// 	Availability: u.Availability,
	// 	Rental_costs: u.Rental_costs,
	// 	Category:     u.Category,
	// }
	if u.User_id < 0 {
		return errors.New("user_id is required")
	}
	if u.Product_id < 0 {
		return errors.New("product is required")
	}
	if time.Time(u.Return_at).Before(time.Time(u.Rented_at)) {
		return errors.New("return date must be after rental date")
	}
	err := s.serv.CreateHistory(u)
	if err != nil {
		return fmt.Errorf("Cannot Create history: %w", err)
	}
	return nil
}

func (s *MysqlServ) GetRentalHistory(uid int) ([]model.RentalHistory, error) {

	if uid < 0 {
		return []model.RentalHistory{}, errors.New("user_id is required")
	}

	data, err := s.serv.GetHistory(uid)
	if err != nil {
		return []model.RentalHistory{}, fmt.Errorf("error cannot find user history: %w", err)
	}
	return data, nil
}
