package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"go-user-crud/internal/application/user/command"
	"go-user-crud/internal/application/user/query"
	"go-user-crud/internal/domain/user"
)

type UserHandler struct {
	Create *command.CreateUserCommand
	Update *command.UpdateUserCommand
	Delete *command.DeleteUserCommand
	Get    *query.GetUserQuery
	List   *query.ListUserQuery
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var u user.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.Create.Execute(&u); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(u)
}

func (h *UserHandler) ListUser(w http.ResponseWriter, r *http.Request) {
	users, _ := h.List.Execute()
	json.NewEncoder(w).Encode(users)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := parseID(r.URL.Path)
	u, err := h.Get.Execute(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(u)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := parseID(r.URL.Path)
	var u user.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	u.ID = id
	if err := h.Update.Execute(&u); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := parseID(r.URL.Path)
	h.Delete.Execute(id)
	w.WriteHeader(http.StatusNoContent)
}

func parseID(path string) int64 {
	parts := strings.Split(path, "/")
	id, _ := strconv.ParseInt(parts[len(parts)-1], 10, 64)
	return id
}
