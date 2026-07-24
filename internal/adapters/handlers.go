package adapters

import (
	"encoding/json"
	"fmt"
	"goakm/internal/adapters/jwtx"
	"goakm/internal/domain"
	"goakm/internal/usecase"
	"net/http"
	"strconv"
	"strings"
)

type UserHandler struct {
	usecase *usecase.UserUseCase
}

func NewUserHandler(uc *usecase.UserUseCase) *UserHandler {
	return &UserHandler{usecase: uc}
}

type createUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// CreateUser godoc
// @Summary      Create a new user
// @Description  Creates a user with a name and email
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user  body      createUserRequest  true  "User to create"
// @Success      201   {object}  domain.User
// @Failure      400   {string}  string  "invalid request"
// @Router       /users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.usecase.CreateUser(r.Context(), req.Name, req.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

// GetUser godoc
// @Summary      Get a user by ID
// @Description  Fetches a single user by their ID
// @Tags         users
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  domain.User
// @Failure      404  {string}  string  "user not found"
// @Router       /users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	user, err := h.usecase.GetUser(r.Context(), id)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) CreateNewUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, tokenPair, err := h.usecase.CreateNewUser(r.Context(), req.Name, req.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	type val struct {
		User      *domain.User
		TokenPair jwtx.TokenPair
	}

	vals := val{
		User:      user,
		TokenPair: tokenPair,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(vals)
}

func (h *UserHandler) GetNewUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	user, tokenPair, str, err := h.usecase.GetNewUser(r.Context(), req.Name, req.Email)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	type val struct {
		Str       string
		User      *domain.User
		TokenPair jwtx.TokenPair
	}

	vals := val{
		Str:       str,
		User:      user,
		TokenPair: tokenPair,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(vals)
}

func (h *UserHandler) Test(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(struct{}{})
}

func (h *UserHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	refreshToken := strings.SplitN(r.Header.Get("Authorization"), " ", 2)
	tokenStruct, err := h.usecase.GetRefreshToken(r.Context(), refreshToken[1])
	fmt.Println(tokenStruct)
	if err != nil {
		return
	}
	type val struct {
		Respose string
	}

	if !tokenStruct.IsValid() {
		vals := val{
			Respose: "Please signup again",
		}
		json.NewEncoder(w).Encode(vals)
		return
	}
	user_id := tokenStruct.UserID
	accessToken, err := h.usecase.GetAccessToken(r.Context(), user_id)

	t := val{
		Respose: accessToken,
	}

	json.NewEncoder(w).Encode(t)
}
