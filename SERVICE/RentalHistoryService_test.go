package service

import (
	model "GC3/Model"
	"GC3/mocks"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateRentalHistory(t *testing.T) {

	t.Run("Success Case", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}
		p := model.RentalHistory{
			User_id:     1,
			Product_id:  1,
			Rental_cost: 20,
			Rented_at:   time.Now(),
			Return_at:   time.Now().Add(48 * time.Hour),
		}

		mockRepo.On("CreateHistory", p).Return(nil).Once()

		err := service.CreateRentalHistory(p)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Validation Failure", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}
		p := model.RentalHistory{
			User_id:     1,
			Product_id:  1,
			Rental_cost: 20,
			Rented_at:   time.Now(),
			Return_at:   time.Now().Add(-48 * time.Hour),
		}

		mockRepo.On("CreateHistory", p).Return(nil).Once()

		err := service.CreateRentalHistory(p)

		assert.Error(t, err)
		assert.Equal(t, "return date must be after rental date", err.Error())

		mockRepo.AssertNotCalled(t, "CreateProduct", mock.Anything)
	})
}

func TestGetRentalHistory(t *testing.T) {

	t.Run("Success Case", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}
		dummyProducts := []model.RentalHistory{
			{History_id: 1, User_id: 1, Product_id: 10, Rental_cost: 50},
			{History_id: 2, User_id: 1, Product_id: 11, Rental_cost: 30},
		}

		mockRepo.On("GetHistory", 1).Return(dummyProducts, nil).Once()

		result, err := service.GetRentalHistory(1)

		assert.NoError(t, err)
		assert.Equal(t, 2, len(result))
		assert.Equal(t, 50.0, result[0].Rental_cost)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Validation Failure", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}

		result, err := service.GetRentalHistory(-1)
		assert.Error(t, err)
		assert.Equal(t, "user_id is required", err.Error())
		assert.Empty(t, result)

		mockRepo.AssertNotCalled(t, "CreateProduct", mock.Anything)
	})
}
