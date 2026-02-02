package repository

import (
	model "GC3/Model"
	"fmt"

	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUser(user model.Users) error
	FindByUname(email string) (model.Users, error)
	UpdateUser(email string, user model.Users) error
	CreateHistory(bookhis model.RentalHistory) error
	GetHistory(uid int) ([]model.RentalHistory, error)
	CreateProduct(book model.Product) error
	GetProduct() ([]model.Product, error)
	MarkVerified(user model.Users) error
	FindByToken(token string) (model.Users, error)
	UpdateProduct(book model.Product) error
}

type MysqlRepository struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) UserRepository {
	return &MysqlRepository{
		db: db,
	}
}

// Create a new user
func (r *MysqlRepository) CreateUser(user model.Users) error {

	if err := r.db.Create(&user).Error; err != nil {
		return err
	}

	return nil
}

// Find By email
func (r *MysqlRepository) FindByUname(email string) (model.Users, error) {
	var user model.Users
	result := r.db.Where("email = ? AND is_verified = TRUE", email).First(&user)
	if result.Error != nil {
		fmt.Println(result.Error)
		return model.Users{}, result.Error
	}

	return user, nil
}

func (r *MysqlRepository) UpdateUser(email string, user model.Users) error {

	err := r.db.Where("email = ? AND is_verified = TRUE", email).Updates(user).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *MysqlRepository) UpdateProduct(book model.Product) error {

	err := r.db.Where("book_id = ?", book.Book_id).Updates(book).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *MysqlRepository) FindByToken(token string) (model.Users, error) {
	var user model.Users
	err := r.db.Where("verification_token = ?", token).First(&user).Error
	return user, err
}

func (r *MysqlRepository) MarkVerified(user model.Users) error {
	return r.db.Model(user).Where("email = ?", user.Email).Updates(map[string]interface{}{
		"is_verified":        true,
		"verification_token": "",
	}).Error
}

// Create history
func (r *MysqlRepository) CreateHistory(bookhis model.RentalHistory) error {

	if err := r.db.Table("rental_history").Create(&bookhis).Error; err != nil {
		return err
	}

	return nil
}

// Get history
func (r *MysqlRepository) GetHistory(uid int) ([]model.RentalHistory, error) {

	var data []model.RentalHistory
	err := r.db.Table("rental_history").Where("user_id = ? AND is_verified = TRUE", uid).Find(&data).Error

	if err != nil {
		return []model.RentalHistory{}, err
	}

	return data, nil
}

// Create Product
func (r *MysqlRepository) CreateProduct(book model.Product) error {

	if err := r.db.Table("product").Create(&book).Error; err != nil {
		return err
	}

	return nil
}

// Get product
func (r *MysqlRepository) GetProduct() ([]model.Product, error) {

	var data []model.Product
	err := r.db.Table("product").Find(&data).Error

	if err != nil {
		return []model.Product{}, err
	}
	return data, nil
}
