package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"hadezbox/models"
)

const (
	sessionCookie     = "hadezbox_session"
	sessionTTL        = 30 * 24 * time.Hour
	bcryptCost        = 12
	minPasswordLength = 8
	maxPasswordBytes  = 72 // limite do bcrypt
	maxEmailLength    = 254
	userContextKey    = "user"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

type AuthHandler struct {
	db           *gorm.DB
	secureCookie bool
	limiter      *attemptLimiter // tentativas de login erradas
	signups      *attemptLimiter // contas criadas
	dummyHash    []byte
}

func NewAuthHandler(db *gorm.DB, secureCookie bool) *AuthHandler {
	// Hash usado quando o usuário não existe, para a resposta levar o mesmo tempo.
	dummy, _ := bcrypt.GenerateFromPassword([]byte("hadezbox-dummy-password"), bcryptCost)
	return &AuthHandler{
		db:           db,
		secureCookie: secureCookie,
		limiter:      newAttemptLimiter(10, 15*time.Minute),
		signups:      newAttemptLimiter(5, time.Hour),
		dummyHash:    dummy,
	}
}

type signUpRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type signInRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (h *AuthHandler) SignUp(c *gin.Context) {
	signupKey := c.ClientIP()
	if !h.signups.allow(signupKey) {
		respondError(c, http.StatusTooManyRequests, "too_many_attempts", "Muitas contas criadas a partir desta conexão. Tente de novo mais tarde.")
		return
	}

	var req signUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_payload", "Os dados enviados não são um JSON válido.")
		return
	}
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if message := validateSignUp(req); message != "" {
		respondError(c, http.StatusBadRequest, "validation_error", message)
		return
	}

	var taken models.User
	result := h.db.Where("username = ? OR email = ?", req.Username, req.Email).Limit(1).Find(&taken)
	if result.Error != nil {
		log.Printf("erro ao verificar usuário: %v", result.Error)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível criar a conta.")
		return
	}
	if result.RowsAffected > 0 {
		if taken.Email == req.Email {
			respondError(c, http.StatusConflict, "email_taken", "Já existe uma conta com este e-mail.")
		} else {
			respondError(c, http.StatusConflict, "username_taken", "Este nome de usuário já está em uso.")
		}
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		log.Printf("erro ao gerar hash: %v", err)
		respondError(c, http.StatusInternalServerError, "internal_error", "Não foi possível criar a conta.")
		return
	}

	user := models.User{Username: req.Username, Email: req.Email, PasswordHash: string(hash)}
	if err := h.db.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			respondError(c, http.StatusConflict, "account_taken", "Este nome de usuário ou e-mail já está em uso.")
			return
		}
		log.Printf("erro ao criar usuário: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível criar a conta.")
		return
	}
	// Só contas criadas contam para o limite; erros de formulário não.
	h.signups.fail(signupKey)

	if !h.startSession(c, user.ID) {
		return
	}
	c.JSON(http.StatusCreated, user)
}

func (h *AuthHandler) SignIn(c *gin.Context) {
	key := "signin:" + c.ClientIP()
	if !h.limiter.allow(key) {
		respondError(c, http.StatusTooManyRequests, "too_many_attempts", "Muitas tentativas de entrar. Aguarde alguns minutos e tente de novo.")
		return
	}

	var req signInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_payload", "Os dados enviados não são um JSON válido.")
		return
	}
	login := strings.ToLower(strings.TrimSpace(req.Login))
	if login == "" || req.Password == "" {
		respondError(c, http.StatusBadRequest, "validation_error", "Informe seu usuário ou e-mail e a senha.")
		return
	}

	var user models.User
	result := h.db.Where("username = ? OR email = ?", login, login).Limit(1).Find(&user)
	if result.Error != nil {
		log.Printf("erro ao buscar usuário: %v", result.Error)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível entrar agora.")
		return
	}

	hash := h.dummyHash
	if result.RowsAffected > 0 {
		hash = []byte(user.PasswordHash)
	}
	passwordOK := bcrypt.CompareHashAndPassword(hash, []byte(req.Password)) == nil
	if result.RowsAffected == 0 || !passwordOK {
		h.limiter.fail(key)
		respondError(c, http.StatusUnauthorized, "invalid_credentials", "Usuário, e-mail ou senha incorretos.")
		return
	}
	h.limiter.reset(key)

	// Aproveita para limpar sessões vencidas desta pessoa.
	h.db.Where("user_id = ? AND expires_at < ?", user.ID, time.Now()).Delete(&models.Session{})

	if !h.startSession(c, user.ID) {
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) SignOut(c *gin.Context) {
	if token, err := c.Cookie(sessionCookie); err == nil && token != "" {
		if err := h.db.Where("token_hash = ?", hashToken(token)).Delete(&models.Session{}).Error; err != nil {
			log.Printf("erro ao encerrar sessão: %v", err)
		}
	}
	h.setCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) Me(c *gin.Context) {
	user := currentUser(c)
	if user == nil {
		respondError(c, http.StatusUnauthorized, "unauthorized", "Você não está conectado.")
		return
	}
	c.JSON(http.StatusOK, user)
}

// LoadUser identifica quem está conectado pelo cookie, sem bloquear a requisição.
func (h *AuthHandler) LoadUser(c *gin.Context) {
	token, err := c.Cookie(sessionCookie)
	if err != nil || token == "" {
		c.Next()
		return
	}

	var session models.Session
	result := h.db.Where("token_hash = ? AND expires_at > ?", hashToken(token), time.Now()).Limit(1).Find(&session)
	if result.Error != nil {
		log.Printf("erro ao carregar sessão: %v", result.Error)
		c.Next()
		return
	}
	if result.RowsAffected == 0 {
		h.setCookie(c, "", -1)
		c.Next()
		return
	}

	var user models.User
	if err := h.db.First(&user, session.UserID).Error; err == nil {
		c.Set(userContextKey, &user)
	}
	c.Next()
}

// RequireUser barra quem não está conectado.
func RequireUser(c *gin.Context) {
	if currentUser(c) == nil {
		respondError(c, http.StatusUnauthorized, "unauthorized", "Entre na sua conta para continuar.")
		return
	}
	c.Next()
}

func currentUser(c *gin.Context) *models.User {
	value, ok := c.Get(userContextKey)
	if !ok {
		return nil
	}
	user, _ := value.(*models.User)
	return user
}

func (h *AuthHandler) startSession(c *gin.Context, userID uint) bool {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		log.Printf("erro ao gerar token: %v", err)
		respondError(c, http.StatusInternalServerError, "internal_error", "Não foi possível iniciar a sessão.")
		return false
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	session := models.Session{TokenHash: hashToken(token), UserID: userID, ExpiresAt: time.Now().Add(sessionTTL)}
	if err := h.db.Create(&session).Error; err != nil {
		log.Printf("erro ao salvar sessão: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível iniciar a sessão.")
		return false
	}
	h.setCookie(c, token, int(sessionTTL.Seconds()))
	return true
}

func (h *AuthHandler) setCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func validateSignUp(req signUpRequest) string {
	if !usernamePattern.MatchString(req.Username) {
		return "O nome de usuário deve ter de 3 a 20 caracteres: letras sem acento, números ou _."
	}
	if req.Email == "" || len(req.Email) > maxEmailLength {
		return "Informe um e-mail válido."
	}
	if addr, err := mail.ParseAddress(req.Email); err != nil || addr.Address != req.Email || !strings.Contains(req.Email, ".") {
		return "Informe um e-mail válido."
	}
	if len([]rune(req.Password)) < minPasswordLength {
		return "A senha deve ter pelo menos 8 caracteres."
	}
	if len(req.Password) > maxPasswordBytes {
		return "A senha é longa demais (máximo de 72 bytes)."
	}
	return ""
}

// attemptLimiter conta tentativas por chave (IP) numa janela de tempo.
type attemptLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	counts map[string]*attempts
}

type attempts struct {
	count int
	reset time.Time
}

func newAttemptLimiter(max int, window time.Duration) *attemptLimiter {
	return &attemptLimiter{max: max, window: window, counts: make(map[string]*attempts)}
}

func (l *attemptLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.counts[key]
	if !ok || time.Now().After(entry.reset) {
		return true
	}
	return entry.count < l.max
}

func (l *attemptLimiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.counts) > 10000 {
		for k, v := range l.counts {
			if now.After(v.reset) {
				delete(l.counts, k)
			}
		}
	}
	entry, ok := l.counts[key]
	if !ok || now.After(entry.reset) {
		l.counts[key] = &attempts{count: 1, reset: now.Add(l.window)}
		return
	}
	entry.count++
}

func (l *attemptLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.counts, key)
}
