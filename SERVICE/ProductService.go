package service

import (
	model "GC3/Model"
	"errors"
	"fmt"
)

func (s *MysqlServ) CreateProduct(u model.Product) error {

	// a := model.Product{
	// 	Name:         u.Name,
	// 	ISBN:         u.ISBN,
	// 	Availability: u.Availability,
	// 	Rental_costs: u.Rental_costs,
	// 	Category:     u.Category,
	// }
	fmt.Printf("DEBUG: Testing Product: %+v\n", u) // ADD THIS
	if u.Rental_costs <= 0 || u.Availability == "" || u.Category == "" || u.ISBN == "" || u.Name == "" {
		fmt.Println("DEBUG: Validation Failed!") // AND THIS
		return errors.New("all fields need to be filled")
	}

	err := s.serv.CreateProduct(u)
	if err != nil {
		return fmt.Errorf("Cannot Create history: %w", err)
	}
	return nil
}

func (s *MysqlServ) GetProduct() ([]model.Product, error) {
	data, err := s.serv.GetProduct()
	if err != nil {
		return []model.Product{}, fmt.Errorf("Cannot Create book: %w", err)
	}

	return data, nil
}

func (s *MysqlServ) UpdateProduct(book model.Product) error {
	err := s.serv.UpdateProduct(book)
	if err != nil {
		return fmt.Errorf("Cannot Update book: %w", err)
	}

	return nil
}
