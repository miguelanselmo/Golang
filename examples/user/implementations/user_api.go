package user

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type UserApi[I, O UserDTO] struct {
	service UserService[I, O]
}

func NewUserApi(service UserService[UserDTO, UserDTO]) *UserApi[UserDTO, UserDTO] {
	return &UserApi[UserDTO, UserDTO]{service: service}
}

// GetUser retrieves a user by ID
// @Summary Get a user by ID
// @Description Get a user by their unique identifier
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} UserDTO
// @Failure 500 {string} string "Internal Server Error"
// @Router /users/{id} [get]
func (ua *UserApi[I, O]) GetUser(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	user, err := ua.service.GetUser(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(user)
}

// CreateUser creates a new user
// @Summary Create a new user
// @Description Create a new user with the provided information
// @Tags users
// @Accept json
// @Produce json
// @Param user body UserDTO true "User object to be created"
// @Success 201 {string} string "Created"
// @Failure 400 {string} string "Bad Request"
// @Failure 500 {string} string "Internal Server Error"
// @Router /users [post]
func (ua *UserApi[I, O]) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user I
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := ua.service.CreateUser(&user); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// UpdateUser updates an existing user
// @Summary Update a user
// @Description Update an existing user with the provided information
// @Tags users
// @Accept json
// @Produce json
// @Param user body UserDTO true "User object to be updated"
// @Success 204 {string} string "No Content"
// @Failure 400 {string} string "Bad Request"
// @Failure 500 {string} string "Internal Server Error"
// @Router /users [put]
func (ua *UserApi[I, O]) UpdateUser(w http.ResponseWriter, r *http.Request) {
	var user I
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := ua.service.UpdateUser(&user); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DeleteUser deletes a user by ID
// @Summary Delete a user
// @Description Delete a user by their unique identifier
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 204 {string} string "No Content"
// @Failure 500 {string} string "Internal Server Error"
// @Router /users/{id} [delete]
func (ua *UserApi[I, O]) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := ua.service.DeleteUser(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListUsers retrieves all users
// @Summary List all users
// @Description Get a list of all users
// @Tags users
// @Accept json
// @Produce json
// @Success 200 {array} UserDTO
// @Failure 500 {string} string "Internal Server Error"
// @Router /users [get]
func (ua *UserApi[I, O]) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := ua.service.ListUsers()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(users)
}
