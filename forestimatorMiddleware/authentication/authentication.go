package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/wneessen/go-mail"
	_ "modernc.org/sqlite"
)

// --- CONFIGURATION ---
const (
	ProxyPort    = ":47105"
	BackendPort  = "http://localhost:47100"
	JWTSecret    = "your_super_secret_key"
	DatabaseFile = "./authUsers.db"
)

// --- MODELS ---
type User struct {
	ID           int
	Username     string
	Name         string
	Mail         string
	PasswordHash string
}

type LoginRequest struct {
	Username     string `json:"username"`
	PasswordHash string `json:"password_hash"` // Assuming client sends pre-hashed or plain for demo
}

type RegisterRequest struct {
	Username     string `json:"username"`
	Name         string `json:"userforename"`
	Mail         string `json:"usermail"`
	PasswordHash string `json:"password_hash"` // Assuming client sends pre-hashed or plain for demo
}

type Database struct {
	Conn *sql.DB
}

// --tools

func HtmlHyperlink(link string, description string) string {
	return "<a href=\"" + link + "\">" + description + "</a>"
}

func HtmlDocTypeHtml(text string) string {
	return "<!DOCTYPE html>\n<html>\n" + text + "\n</html>\n"
}

func SendEmail(recipient string, subject string, msg string) {
	// Sender data.
	m := mail.NewMsg()
	if err := m.From("tthissen@uliege.be"); err != nil {
		log.Fatalf("failed to set From address: %s", err)
	}
	if err := m.To(recipient); err != nil {
		log.Fatalf("failed to set To address: %s", err)
	}
	m.Subject(subject)
	m.SetBodyString(mail.TypeTextHTML, msg)

	// Secondly the mail client
	c, err := mail.NewClient("smtp.ulg.ac.be",
		mail.WithPort(465), mail.WithSMTPAuth(mail.SMTPAuthLogin),
		mail.WithUsername("tthissen@uliege.be"), mail.WithPassword(",H':^?3]k7NixM"),
		mail.WithSSLPort(false))
	if err != nil {
		log.Fatalf("failed to create mail client: %s", err)
	}

	// Finally let's send out the mail
	if err := c.DialAndSend(m); err != nil {
		log.Fatalf("failed to send mail: %s", err)
	}
}

// --- DATABASE LOGIC ---

func InitDatabase(path string) (*Database, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	query := `
        CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            usermail TEXT NOT NULL UNIQUE,
            username TEXT NOT NULL,
            userforename TEXT NOT NULL,
            password_hash TEXT NOT NULL,
			confirmed INTEGER NOT NULL
        );`
	_, err = db.Exec(query)
	if err != nil {
		return nil, err
	}

	// Seed a test user if none exists (Username: admin, Hash: 1234)
	_, _ = db.Exec("INSERT OR IGNORE INTO users (username, password_hash) VALUES (?, ?)", "admin", "1234")

	return &Database{Conn: db}, nil
}

func (d *Database) ValidateUserOnly(usermail, hash string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE usermail=? AND password_hash=?)"
	err := d.Conn.QueryRow(query, usermail, hash).Scan(&exists)
	if exists && err != nil {
		validated, err := d.ValidateMailConfirmation(usermail)
		return validated, err
	}
	return false, err
}

func (d *Database) ValidateUser(usermail, hash string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE usermail=? AND password_hash=?)"
	err := d.Conn.QueryRow(query, usermail, hash).Scan(&exists)
	return exists, err
}

func (d *Database) ValidateMailConfirmation(usermail string) (bool, error) {
	var confirmed int
	query := "SELECT confirmed(SELECT 1 FROM users WHERE usermail=?)"
	err := d.Conn.QueryRow(query, usermail).Scan(&confirmed)
	if confirmed > 0 {
		return true, err
	}
	return false, err
}

func GenerateRegisterToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func CreateToken(username string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user": username,
		"exp":  time.Now().Add(time.Hour * 24).Unix(),
	})
	return token.SignedString([]byte(JWTSecret))
}

func ValidateToken(tokenStr string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return []byte(JWTSecret), nil
	})

	if err != nil || !token.Valid {
		return "", fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("invalid claims")
	}

	return claims["user"].(string), nil
}

// --- MIDDLEWARE & HANDLERS ---

type Server struct {
	db *Database
}

// LoginHandler handles the /login endpoint
func (s *Server) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	valid, err := s.db.ValidateUser(req.Username, req.PasswordHash)
	if err != nil || !valid {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	token, err := CreateToken(req.Username)
	if err != nil {
		http.Error(w, "Token creation failed", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"token": token})
	log.Print("Token sent! to %s", req.Username)
	return
}

func (s *Server) ConfirmMail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	token := r.URL.Query().Get("token")
	filePath := "registerToken/" + token + ".tok"

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		log.Print("Error mail confirm token does not exist")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Votre Mail n'a pas pu etre confirmé! Soit vous l'avez deja confirmé soit vous ne l'avez pas encore enregistré."))
		return
	}

	// Read the email from the file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	email := string(data)
	query := "UPDATE users SET confirmed = 1 WHERE usermail=?;"
	_, err = s.db.Conn.Exec(query, email)
	if err != nil {
		log.Print("Error confirming user in database: "+email+"\n", err)
		return
	}
	err = os.Remove(filePath)
	if err != nil {
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Merci de confirmer votre mail. Vous pouvez maintenant utiliser les fonctions avancées de Forestimator."))
	return
}

func (s *Server) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	valid, err := s.db.ValidateUser(req.Mail, req.PasswordHash)
	if err != nil || !valid {
		_, err = s.db.Conn.Exec("INSERT INTO users (usermail, username, userforename, password_hash, confirmed) VALUES (?, ?, ?, ?, ?)", req.Mail, req.Username, req.Name, req.PasswordHash, 0)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"response": "nok"})
			log.Printf("Database Error registering new user! %s", err)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"response": "ok"})
		log.Printf("New user registered. %s", req.Username)
		token := GenerateRegisterToken()
		filePath := filepath.Join("registerToken/", token+".tok")
		os.WriteFile(filePath, []byte(req.Mail), 0777)
		text := "Chèr/e " + req.Username + ",\nVeuillez suivre ce " + HtmlHyperlink("https://forestimator.gembloux.ulg.ac.be/dev/confirm?token="+token, "lien") + " pour confirmer votre adresse mail."
		page := HtmlDocTypeHtml(text)
		SendEmail(req.Mail, "Forestimator: Verifiez votre adresse mail", page)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"response": "nok"})
	log.Printf("Database Error registering new user! %s", err)
	return
}

func (s *Server) AuthProxyMiddleware(next http.Handler) http.Handler {

	target, _ := url.Parse(BackendPort)
	proxy := httputil.NewSingleHostReverseProxy(target)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" || r.URL.Path == "/register" || r.URL.Path == "/confirm" {
			next.ServeHTTP(w, r)
			return
		}
		// 2. Check for Authorization header (Bearer <token>)
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			username, err := ValidateToken(tokenStr)
			if err != nil {
				log.Printf("Not registered user.")
			} else {
				log.Printf("Registered user.")
				r.Header.Set("X-Authenticated-User", username)
			}
		}
		log.Printf("[Proxy] Forwarding request for %s to %s\n", r.URL.Path, BackendPort)
		proxy.ServeHTTP(w, r)
		log.Printf("[Proxy] response: %s \n",w)

	})
}

func main() {
	// Initialize DB
	db, err := InitDatabase(DatabaseFile)
	if err != nil {
		log.Fatal(err)
	}
	server := &Server{db: db}

	// Setup Router
	mux := http.NewServeMux()
	mux.HandleFunc("/login", server.LoginHandler)
	mux.HandleFunc("/confirm", server.ConfirmMail)
	mux.HandleFunc("/register", server.RegisterHandler)

	// Wrap the entire router with Auth Middleware
	wrappedMux := server.AuthProxyMiddleware(mux)

	// Start Proxy Server
	log.Printf("Proxy Gateway running on %s\n", ProxyPort)
	if err := http.ListenAndServe(ProxyPort, wrappedMux); err != nil {
		log.Fatal(err)
	}
}
