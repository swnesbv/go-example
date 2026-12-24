package profile

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// keyDir вне каталога статики: раньше ключи лежали в ./sfl/static/key
// и скачивались любым посетителем через /static/key/...
const keyDir = "./data/key"

func WhoisWho(w http.ResponseWriter, r *http.Request) *AuthUser {
	// Каждая кука проверяется отдельно (раньше err перезатирался трижды).
	email, err := r.Cookie("email")
	if err != nil {
		http.Redirect(w, r, "/en-login", http.StatusSeeOther)
		return nil
	}
	private, err := r.Cookie("private")
	if err != nil {
		http.Redirect(w, r, "/en-login", http.StatusSeeOther)
		return nil
	}
	b, err := r.Cookie("auth")
	if err != nil {
		http.Redirect(w, r, "/en-login", http.StatusSeeOther)
		return nil
	}

	// Защита от path traversal: значения кук — недоверенные данные.
	if email.Value != filepath.Base(email.Value) || private.Value != filepath.Base(private.Value) {
		http.Error(w, "bad cookie", http.StatusBadRequest)
		return nil
	}

	prvRed, err := os.ReadFile(filepath.Join(keyDir, email.Value, private.Value+".pem"))
	if err != nil {
		http.Redirect(w, r, "/en-login", http.StatusSeeOther) // без panic
		return nil
	}
	block, _ := pem.Decode(prvRed)
	if block == nil { // pem.Decode может вернуть nil
		http.Error(w, "bad key file", http.StatusInternalServerError)
		return nil
	}
	prvkey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		http.Error(w, "bad key", http.StatusInternalServerError)
		return nil
	}
	data, err := base64.StdEncoding.DecodeString(b.Value)
	if err != nil {
		http.Error(w, "bad auth cookie", http.StatusBadRequest)
		return nil
	}
	c, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, prvkey, data, []byte("orders"))
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return nil
	}
	var cls *AuthUser
	if err := json.Unmarshal(c, &cls); err != nil {
		http.Error(w, "bad auth data", http.StatusBadRequest)
		return nil
	}
	return cls
}

func qAllProfile(ctx context.Context, w http.ResponseWriter, conn *pgxpool.Pool) (pgx.Rows, error) {
	rows, err := conn.Query(ctx, "SELECT user_id,username,email FROM users")
	if err != nil {
		http.Error(w, "db query error", http.StatusInternalServerError)
	}
	return rows, err
}