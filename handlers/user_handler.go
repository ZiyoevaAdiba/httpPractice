package handlers

import (
	"errors"
	"github.com/ZiyoevaAdiba/httpPractice/models"
	"github.com/ZiyoevaAdiba/httpPractice/pkg/logger"
	"github.com/ZiyoevaAdiba/httpPractice/pkg/myErrors"
	"github.com/ZiyoevaAdiba/httpPractice/services"

	"go.uber.org/zap"

	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type UserHandler struct {
	service *services.UserService
	log     *logger.Logger
}

func New(service *services.UserService, log *logger.Logger) *UserHandler {
	return &UserHandler{
		service: service,
		log:     log,
	}
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, _ *http.Request) {
	// getting all users from the storage
	allUsers, err := h.service.GetAll()
	if err != nil {
		errDTO := myErrors.ErrorDTO{Message: err.Error()}
		http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		return
	}

	// encoding all users to JSON and writing the response
	if err := json.NewEncoder(w).Encode(allUsers); err != nil {
		h.log.Error("Could not write response",
			zap.String("error msg", err.Error()))

		fmt.Println("error writing response", err)
		return
	}
}

func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		h.log.Error("Could not parse id from path")

		errDTO := myErrors.ErrorDTO{Message: err.Error()}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	user, err := h.service.GetByID(id)
	if err != nil {
		errDTO := myErrors.ErrorDTO{Message: err.Error()}

		if errors.Is(err, myErrors.ErrUserNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
			return
		}

		http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(user); err != nil {
		h.log.Error("Could not write response",
			zap.String("error msg", err.Error()))

		fmt.Println("error writing response", err)
		return
	}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	user, err := models.DecodeUser(r)
	if err != nil {
		errDTO := myErrors.ErrorDTO{Message: err.Error()}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err := h.service.Create(user); err != nil {
		errDTO := myErrors.ErrorDTO{Message: err.Error()}

		if errors.Is(err, myErrors.ErrUserAlreadyExists) {
			http.Error(w, errDTO.ToString(), http.StatusBadRequest)
			return
		}

		http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		errDTO := myErrors.ErrorDTO{Message: err.Error()}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	user, err := models.DecodeUser(r)
	if err != nil {
		errDTO := myErrors.ErrorDTO{Message: err.Error()}
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err := h.service.Update(id, user); err != nil {
		errDTO := myErrors.ErrorDTO{Message: err.Error()}
		if errors.Is(err, myErrors.ErrUserNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
			return
		}
		http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		return
	}
}
