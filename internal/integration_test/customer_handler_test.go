package integration_test

import (
	"bytes"
	"encoding/json"
	"go-customer-svc/internal/dto"
	"go-customer-svc/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomerHandler(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		t.Run("When customer does not exists, should create customer successfully", func(t *testing.T) {
			TruncateAll(t, "customer")
			body := dto.UpsertCustomerRequest{
				Name:        "Alice Doe",
				Email:       "alice@example.com",
				Phone:       "+62812123913888",
				DateOfBirth: "1995-01-01",
				NationalID:  "8392183918",
			}

			result := post(t, "/customers", body)

			var response dto.Response[dto.CustomerResponse]
			var customer model.Customer
			assert.Equal(t, http.StatusCreated, result.Code)
			require.NoError(t, json.Unmarshal(result.Body.Bytes(), &response))
			err := testDB.First(&customer, "id = ?", response.Data.ID).Error
			require.NoError(t, err)
			assert.Equal(t, body.Name, customer.Name)
			assert.Equal(t, body.Email, customer.Email)
		})

		t.Run("When one of required field is missing, should return bad request", func(t *testing.T) {
			TruncateAll(t, "customer")
			body := dto.UpsertCustomerRequest{
				Name:        "Alice Doe",
				Phone:       "+62812123913888",
				DateOfBirth: "1995-01-01",
				NationalID:  "8392183918",
			}

			post(t, "/customers", body)
			secondResult := post(t, "/customers", body)

			var response dto.Response[dto.CustomerResponse]
			require.NoError(t, json.Unmarshal(secondResult.Body.Bytes(), &response))
			assert.Equal(t, http.StatusBadRequest, secondResult.Code)
			assert.Equal(t, "Key: 'UpsertCustomerRequest.Email' Error:Field validation for 'Email' failed on the 'required' tag", response.Error)
			assert.Nil(t, response.Data)
		})

		t.Run("When customer email is already exists, should not create customer and return conflict", func(t *testing.T) {
			TruncateAll(t, "customer")
			body := dto.UpsertCustomerRequest{
				Name:        "Alice Doe",
				Email:       "alice@example.com",
				Phone:       "+62812123913888",
				DateOfBirth: "1995-01-01",
				NationalID:  "8392183918",
			}

			post(t, "/customers", body)
			secondResult := post(t, "/customers", body)

			var response dto.Response[dto.CustomerResponse]
			require.NoError(t, json.Unmarshal(secondResult.Body.Bytes(), &response))
			assert.Equal(t, http.StatusConflict, secondResult.Code)
			assert.Equal(t, "customer with email: alice@example.com or national id: 8392183918 already exists", response.Error)
			assert.Nil(t, response.Data)
		})
	})

	t.Run("FindById", func(t *testing.T) {
		t.Run("When customer exists, should return existing customer", func(t *testing.T) {
			TruncateAll(t, "customer")
			customer := model.Customer{
				Name:        "John Doe",
				Email:       "john@example.com",
				Phone:       "+62812123913888",
				DateOfBirth: "1995-01-01",
				NationalID:  "2138109831",
			}
			_ = testDB.Create(&customer)

			result := get(t, "/customers/"+customer.ID.String())

			var response dto.Response[dto.CustomerResponse]
			require.NoError(t, json.Unmarshal(result.Body.Bytes(), &response))
			assert.Equal(t, http.StatusOK, response.Code)
			assert.Equal(t, customer.Name, response.Data.Name)
		})

		t.Run("When customer does not exists, should return 404", func(t *testing.T) {
			TruncateAll(t, "customer")

			result := get(t, "/customers/random-uuid")

			var response dto.Response[dto.CustomerResponse]
			require.NoError(t, json.Unmarshal(result.Body.Bytes(), &response))
			assert.Equal(t, http.StatusNotFound, response.Code)
			assert.Nil(t, response.Data)
		})
	})

	t.Run("UpdateById", func(t *testing.T) {
		t.Run("When customer exists, should update existing customer data", func(t *testing.T) {
			TruncateAll(t, "customer")
			customer := model.Customer{
				Name:        "John Doe",
				Email:       "john@example.com",
				Phone:       "+62812123913888",
				DateOfBirth: "1995-01-01",
				NationalID:  "2138109831",
			}
			_ = testDB.Create(&customer)
			body := dto.UpsertCustomerRequest{
				Name:        "Alice Doe Updated",
				Email:       "alice@example.com",
				Phone:       "+62812123913888",
				DateOfBirth: "1995-01-01",
				NationalID:  "8392183918",
			}

			result := put(t, "/customers/"+customer.ID.String(), body)

			var response dto.Response[dto.CustomerResponse]
			require.NoError(t, json.Unmarshal(result.Body.Bytes(), &response))
			assert.Equal(t, http.StatusOK, response.Code)
			assert.Equal(t, body.Name, response.Data.Name)
		})

		t.Run("When customer does not exists, should not update existing customer data", func(t *testing.T) {
			TruncateAll(t, "customer")
			body := dto.UpsertCustomerRequest{
				Name:        "Alice Doe Updated",
				Email:       "alice@example.com",
				Phone:       "+62812123913888",
				DateOfBirth: "1995-01-01",
				NationalID:  "8392183918",
			}

			result := put(t, "/customers/"+"random-uuid", body)

			var response dto.Response[dto.CustomerResponse]
			require.NoError(t, json.Unmarshal(result.Body.Bytes(), &response))
			assert.Equal(t, http.StatusNotFound, response.Code)
			assert.Nil(t, response.Data)
		})
	})

	t.Run("DeleteById", func(t *testing.T) {
		t.Run("When customer exists, should delete existing customer from the DB", func(t *testing.T) {
			TruncateAll(t, "customer")
			customer := model.Customer{
				Name:        "John Doe",
				Email:       "john@example.com",
				Phone:       "+62812123913888",
				DateOfBirth: "1995-01-01",
				NationalID:  "2138109831",
			}
			_ = testDB.Create(&customer)

			result := delete(t, "/customers/"+customer.ID.String())

			var deletedCustomer model.Customer
			err := testDB.First(&deletedCustomer).Where("id = ? ", deletedCustomer.ID.String()).Error
			require.Error(t, err)
			var response dto.Response[dto.CustomerResponse]
			require.NoError(t, json.Unmarshal(result.Body.Bytes(), &response))
			assert.Equal(t, http.StatusOK, response.Code)
		})

		t.Run("When customer does not exists, should not delete anything", func(t *testing.T) {
			TruncateAll(t, "customer")

			result := delete(t, "/customers/"+"random-uuid")

			var response dto.Response[dto.CustomerResponse]
			require.NoError(t, json.Unmarshal(result.Body.Bytes(), &response))
			assert.Equal(t, http.StatusNotFound, response.Code)
			assert.Nil(t, response.Data)
		})
	})
}

func post(t *testing.T, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)
	return w
}

func put(t *testing.T, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)
	return w
}

func delete(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodDelete, path, nil)
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)
	return w
}

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)
	return w
}
