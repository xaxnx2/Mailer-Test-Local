package service

import (
	helper "GC3/Helper"
	model "GC3/Model"
	repository "GC3/REPOSITORY"
	"fmt"

	"github.com/google/uuid"
)

type Repository interface {
	Register(u *model.Users) error
	Login(u *model.Users) (model.Users, error)
	UpdateUser(u *model.Users) error
	CreateRentalHistory(u model.RentalHistory) error
	GetRentalHistory(uid int) ([]model.RentalHistory, error)
	CreateProduct(u model.Product) error
	GetProduct() ([]model.Product, error)
	UpdateProduct(book model.Product) error
}

type MysqlServ struct {
	serv   repository.UserRepository
	mailer Mailer
}

func NewUserService(serv repository.UserRepository, m Mailer) MysqlServ {
	return MysqlServ{serv: serv, mailer: m}
}

// Register user
func (s *MysqlServ) Register(u model.Users) error {

	token := uuid.New().String()

	pass, err := helper.HashPassword(u.Password)
	if err != nil {
		return fmt.Errorf("failed to Hash password for user %s: %w", u.Username, err)
	}
	a := model.Users{
		User_id:           u.User_id,
		Email:             u.Email,
		Username:          u.Username,
		Password:          pass,
		VerificationToken: token,
		IsVerified:        false,
	}

	err = s.serv.CreateUser(a)
	if err != nil {
		return err
	}

	verifyLink := fmt.Sprintf("http://localhost:8080/verify?token=%s", token)
	err = s.mailer.SendVerification(a.Email, verifyLink)
	if err != nil {
		return err
	}

	return nil
}

// Login User
func (s *MysqlServ) Login(u model.Users) (model.Users, error) {
	dbAccount, err := s.serv.FindByUname(u.Email)
	if err != nil {
		return model.Users{}, fmt.Errorf("error cannot find user: %w", err)
	}
	if !helper.VerifyPassword(dbAccount.Password, u.Password) {
		return model.Users{}, fmt.Errorf("Password is wrong")
	}

	return dbAccount, nil
}

// Update deposit
func (s *MysqlServ) UpdateUser(email string, u model.Users) error {
	if u.Deposit <= 0 {
		return fmt.Errorf("error Deposit needs to be above 0")
	}
	a := model.Users{
		Deposit: u.Deposit,
	}
	err := s.serv.UpdateUser(email, a)
	if err != nil {
		return fmt.Errorf("error cannot update with deposit: %w", err)
	}
	return nil
}

// Send email
func (s *MysqlServ) UpdatePassSendEmail(email string, u model.Users) error {
	if u.Password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	verifyLink := fmt.Sprintf("http://localhost:8080/update-pass?email=%s", email)
	err := s.mailer.SendVerification(email, verifyLink)
	if err != nil {
		return err
	}

	return nil
}

// Update password
func (s *MysqlServ) UpdatePass(email string, u model.Users) error {
	a := model.Users{
		Password: u.Password,
	}
	err := s.serv.UpdateUser(email, a)
	if err != nil {
		return fmt.Errorf("error cannot update password: %w", err)
	}
	return nil

}

// find by token
func (s *MysqlServ) VerifyEmail(token string) error {
	user, err := s.serv.FindByToken(token)
	if err != nil {
		return err
	}
	return s.serv.MarkVerified(user)

}
