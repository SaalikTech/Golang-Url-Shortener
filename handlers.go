package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"URLShortner/middleware"
	"URLShortner/models"
	"URLShortner/utils"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type Handler struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *Handler { return &Handler{DB: db} }

func (h *Handler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/", h.Health).Methods(http.MethodGet)
	r.HandleFunc("/register", h.Register).Methods(http.MethodPost)
	r.HandleFunc("/login", h.Login).Methods(http.MethodPost)
	r.HandleFunc("/{code}", h.Redirect).Methods(http.MethodGet)

	api := r.PathPrefix("/api/v1").Subrouter()
	api.Use(middleware.Auth)
	api.HandleFunc("/urls", h.CreateURL).Methods(http.MethodPost)
	api.HandleFunc("/urls", h.ListURLs).Methods(http.MethodGet)
	api.HandleFunc("/urls/{id:[0-9]+}", h.DeleteURL).Methods(http.MethodDelete)
	api.HandleFunc("/logout", h.Logout).Methods(http.MethodPost)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "go-url-shortener"})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.FirstName == "" || req.LastName == "" {
		writeError(w, http.StatusBadRequest, "first_name and last_name are required")
		return
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		writeError(w, http.StatusBadRequest, "a valid email address is required")
		return
	}
	if len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}
	var existing models.User
	err := h.DB.Where("email = ?", req.Email).First(&existing).Error
	if err == nil {
		writeError(w, http.StatusConflict, "an account with this email already exists")
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusInternalServerError, "could not check existing user")
		return
	}
	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not secure password")
		return
	}
	user := models.User{FirstName: req.FirstName, LastName: req.LastName, Email: req.Email, Password: hash}
	if err := h.DB.Create(&user).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"message": "account created", "user_id": user.ID})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var user models.User
	err := h.DB.Where("email = ?", strings.ToLower(strings.TrimSpace(req.Email))).First(&user).Error
	if err != nil || utils.ComparePasswords(req.Password, user.Password) != nil {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	token, err := middleware.GenerateJWT(user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": token, "token_type": "Bearer"})
}

func (h *Handler) CreateURL(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var req models.CreateURLRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	original := strings.TrimSpace(req.URL)
	parsed, err := url.ParseRequestURI(original)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		writeError(w, http.StatusBadRequest, "url must be a valid http or https URL")
		return
	}
	if req.ExpiresAt != nil && !req.ExpiresAt.After(time.Now()) {
		writeError(w, http.StatusBadRequest, "expires_at must be in the future")
		return
	}

	var record models.ShortURL
	for attempt := 0; attempt < 5; attempt++ {
		code, codeErr := newCode()
		if codeErr != nil {
			writeError(w, http.StatusInternalServerError, "could not generate short code")
			return
		}
		record = models.ShortURL{OriginalURL: original, ShortCode: code, UserID: userID, ExpiresAt: req.ExpiresAt}
		if err := h.DB.Create(&record).Error; err == nil {
			base := strings.TrimRight(os.Getenv("BASE_URL"), "/")
			if base == "" {
				base = "http://localhost:8080"
			}
			writeJSON(w, http.StatusCreated, map[string]any{
				"id": record.ID, "original_url": record.OriginalURL,
				"short_code": record.ShortCode, "short_url": base + "/" + record.ShortCode,
				"clicks": record.Clicks, "expires_at": record.ExpiresAt,
			})
			return
		}
	}
	writeError(w, http.StatusInternalServerError, "could not save shortened URL; please try again")
}

func (h *Handler) ListURLs(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var records []models.ShortURL
	if err := h.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&records).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not retrieve URLs")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"urls": records, "count": len(records)})
}

func (h *Handler) DeleteURL(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid URL id")
		return
	}
	result := h.DB.Where("id = ? AND user_id = ?", uint(id), userID).Delete(&models.ShortURL{})
	if result.Error != nil {
		writeError(w, http.StatusInternalServerError, "could not delete URL")
		return
	}
	if result.RowsAffected == 0 {
		writeError(w, http.StatusNotFound, "URL not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "URL deleted"})
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := mux.Vars(r)["code"]
	// Avoid treating common paths as short codes.
	if code == "favicon.ico" {
		http.NotFound(w, r)
		return
	}
	var record models.ShortURL
	if err := h.DB.Where("short_code = ?", code).First(&record).Error; err != nil {
		writeError(w, http.StatusNotFound, "short URL not found")
		return
	}
	if record.ExpiresAt != nil && time.Now().After(*record.ExpiresAt) {
		writeError(w, http.StatusGone, "short URL has expired")
		return
	}
	h.DB.Model(&record).UpdateColumn("clicks", gorm.Expr("clicks + ?", 1))
	http.Redirect(w, r, record.OriginalURL, http.StatusFound)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	// JWTs are stateless; clients should discard their token.
	writeJSON(w, http.StatusOK, map[string]string{"message": "logged out; discard the bearer token on the client"})
}

func newCode() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("random code: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
