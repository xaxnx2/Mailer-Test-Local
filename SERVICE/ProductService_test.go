package service

import (
	model "GC3/Model"
	"GC3/mocks"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateProduct(t *testing.T) {

	t.Run("Success Case", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}
		p := model.Product{
			Name:         "Go Book",
			ISBN:         "123",
			Availability: "Yes",
			Category:     "Tech",
			Rental_costs: 10,
		}

		// We expect the repo to be called once
		mockRepo.On("CreateProduct", p).Return(nil).Once()

		err := service.CreateProduct(p)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Validation Failure - Fields need to be filled", func(t *testing.T) {
		mockRepo := new(mocks.MockUserRepository)
		service := &MysqlServ{serv: mockRepo}
		p := model.Product{
			Name:         "Valid Name",
			Rental_costs: 10,
		}

		err := service.CreateProduct(p)

		assert.Error(t, err)
		assert.Equal(t, "all fields need to be filled", err.Error())

		// CRITICAL: Ensure the DB was NEVER touched because the cost was too low
		mockRepo.AssertNotCalled(t, "CreateProduct", mock.Anything)
	})
}
func TestGetProduct(t *testing.T) {
	// 1. Initialize the Mock from the 'mocks' package
	mockRepo := new(mocks.MockUserRepository)

	// 2. Inject it into your service
	service := &MysqlServ{serv: mockRepo}

	dummyProducts := []model.Product{
		{Name: "Crime and Punishment", ISBN: "9780679734505", Rental_costs: 50},
		{Name: "Dune", ISBN: "9780441013593", Rental_costs: 10},
	}
	// 3. Set Expectations
	mockRepo.On("GetProduct").Return(dummyProducts, nil)

	// 4. Run your service method
	result, err := service.GetProduct()

	// 5. Check results
	assert.NoError(t, err)
	assert.Equal(t, 2, len(result))
	assert.Equal(t, "Crime and Punishment", result[0].Name)
	mockRepo.AssertExpectations(t)
}
