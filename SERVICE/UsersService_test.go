package service

import (
	helper "GC3/Helper"
	model "GC3/Model"
	"GC3/mocks"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRegister(t *testing.T) {

	t.Run("Success Case", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}
		dummyProducts := model.Users{
			Email:    "BLAH@gmail.com",
			Username: "test",
			Password: "haha",
		}

		mockRepo.On("CreateUser", mock.Anything).Return(nil).Once()

		err := service.Register(dummyProducts)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestLogin(t *testing.T) {

	t.Run("Success Case", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}

		email := "BLAH@gmail.com"
		password := "haha"

		hashedPass, _ := helper.HashPassword(password)
		dummyuser := model.Users{
			Email:    email,
			Password: string(hashedPass),
		}

		mockRepo.On("FindByUname", email).Return(dummyuser, nil).Once()

		input := model.Users{
			Email:    email,
			Password: password,
		}

		result, err := service.Login(input)

		assert.NoError(t, err)
		assert.Equal(t, email, result.Email)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Validation Failure", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}

		email := "BLAH@gmail.com"
		password := "haha"
		wrongPassword := "wrong_pass"

		hashedPass, _ := helper.HashPassword(password)
		dummyuser := model.Users{
			Email:    email,
			Password: string(hashedPass),
		}

		mockRepo.On("FindByUname", email).Return(dummyuser, nil).Once()

		input := model.Users{
			Email:    email,
			Password: wrongPassword,
		}

		result, err := service.Login(input)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Password is wrong")
		assert.Empty(t, result.Username) // Ensure no user data is returned

		mockRepo.AssertExpectations(t)
	})

}

func TestUpdateUser(t *testing.T) {

	t.Run("Success Case update deposit", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)

		service := &MysqlServ{serv: mockRepo}
		dummyProducts := model.Users{
			Deposit: 100,
		}

		mockRepo.On("UpdateUser", "test@email.com", dummyProducts).Return(nil).Once()

		err := service.UpdateUser("test@email.com", dummyProducts)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Success Case update pass", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		mockmailer := new(mocks.MockMailer)
		service := &MysqlServ{serv: mockRepo, mailer: mockmailer}
		email := "test@gmail.com"
		dummyUser := model.Users{Password: "secret123"}

		expectedLink := "http://localhost:8080/update-pass?email=" + email
		mockmailer.On("SendVerification", email, expectedLink).Return(nil).Once()

		err := service.UpdatePassSendEmail(email, dummyUser)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Fail - Empty Password", func(t *testing.T) {
		service := &MysqlServ{} // No mocks needed as it returns early
		err := service.UpdatePassSendEmail("test@gmail.com", model.Users{Password: ""})

		assert.Error(t, err)
		assert.Equal(t, "password cannot be empty", err.Error())
	})

	t.Run("Validation Failure", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}
		dummyProducts := model.Users{
			Deposit: -1,
		}

		err := service.UpdateUser("test@email.com", dummyProducts)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error Deposit needs to be above 0")
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdatePass - Success", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}

		email := "user@example.com"
		inputUser := model.Users{Password: "newpassword123"}

		// Expectation: UpdateUser should be called with the email and a user struct containing the password
		mockRepo.On("UpdateUser", email, mock.MatchedBy(func(u model.Users) bool {
			return u.Password == "newpassword123"
		})).Return(nil).Once()

		err := service.UpdatePass(email, inputUser)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdatePass - Repository Error", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}

		mockRepo.On("UpdateUser", mock.Anything, mock.Anything).
			Return(fmt.Errorf("db error")).Once()

		err := service.UpdatePass("test@test.com", model.Users{Password: "123"})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error cannot update password")
	})

}

func TestEmailVerif(t *testing.T) {
	t.Run("VerifyEmail - Success", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}

		token := "valid-uuid-token"
		dummyUser := model.Users{Email: "test@example.com", IsVerified: false}

		// 1. Mock finding the user by token
		mockRepo.On("FindByToken", token).Return(dummyUser, nil).Once()

		// 2. Mock marking the returned user as verified
		mockRepo.On("MarkVerified", dummyUser).Return(nil).Once()

		err := service.VerifyEmail(token)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("VerifyEmail - Token Not Found", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}

		// If token is invalid, FindByToken returns an error
		mockRepo.On("FindByToken", "bad-token").Return(model.Users{}, fmt.Errorf("not found")).Once()

		err := service.VerifyEmail("bad-token")

		assert.Error(t, err)
		// Ensure MarkVerified is NEVER called if the token is bad
		mockRepo.AssertNotCalled(t, "MarkVerified", mock.Anything)
	})
}
