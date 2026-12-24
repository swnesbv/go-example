package profile

import (
    "context"
    "errors"
    "net/http"
    "net/smtp"
    "os"

    "golang.org/x/crypto/bcrypt"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    "m/authtoken"
)

func hashPassword(password string) (string, error) {
    b, err := bcrypt.GenerateFromPassword([]byte(password), 12)
    return string(b), err
}

func checkPass(password, hash string) bool {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// qCredentials — один запрос вместо qPass+userId/NameUser (оптимизация).
func qCredentials(conn *pgxpool.Pool, email string) (int, string, string, ValidError) {
    var id int
    var username, hash string
    err := conn.QueryRow(context.Background(),
        "SELECT user_id, username, password FROM users WHERE email=$1", email).
        Scan(&id, &username, &hash)
    if errors.Is(err, pgx.ErrNoRows) {
        return 0, "", "", ValidError{Field: err, Message: "Пользователь с таким email не найден", Class: "danger"}
    }
    if err != nil {
        return 0, "", "", ValidError{Field: err, Message: "Ошибка запроса к БД", Class: "danger"}
    }
    return id, username, hash, ValidError{}
}

func profilUser(w http.ResponseWriter, conn *pgxpool.Pool, cls *authtoken.Claims) (*AllUser, error) {
    i := new(AllUser)
    err := conn.QueryRow(context.Background(),
        "SELECT user_id, username, email, password, created_at, updated_at FROM users WHERE user_id=$1",
        cls.User_id).
        Scan(&i.User_id, &i.Username, &i.Email, &i.Password, &i.Created_at, &i.Updated_at)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            http.Error(w, "user not found", http.StatusNotFound)
        } else {
            http.Error(w, "db query error", http.StatusInternalServerError)
        }
        return nil, err
    }
    return i, nil
}

// emailSend: FIX — SMTP_HOST/SMTP_PORT из env (раньше хардкод gmail).
func emailSend(r *http.Request, token, email string) error {
    from := os.Getenv("SMTP_FROM")
    password := os.Getenv("SMTP_PASSWORD")
    if from == "" || password == "" {
        return errors.New("SMTP_FROM/SMTP_PASSWORD не заданы")
    }
    host := os.Getenv("SMTP_HOST")
    if host == "" {
        host = "smtp.gmail.com"
    }
    port := os.Getenv("SMTP_PORT")
    if port == "" {
        port = "587"
    }
    scheme := "http"
    if r.TLS != nil {
        scheme = "https"
    }
    link := scheme + "://" + r.Host + "/verification?veri=" + token

    msg := []byte("From: " + from + "\r\n" +
        "To: " + email + "\r\n" +
        "Subject: Email verification\r\n" +
        "MIME-Version: 1.0\r\n" +
        "Content-Type: text/plain; charset=utf-8\r\n\r\n" +
        "Подтвердите email: " + link + "\r\n")

    auth := smtp.PlainAuth("", from, password, host)
    return smtp.SendMail(host+":"+port, auth, from, []string{email}, msg)
}

func IdUser(w http.ResponseWriter, conn *pgxpool.Pool, id int) (i AllUser, err error) {
    err = conn.QueryRow(context.Background(),
        "SELECT user_id, username, email FROM users WHERE user_id=$1", id).
        Scan(&i.User_id, &i.Username, &i.Email)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            http.Error(w, "user not found", http.StatusNotFound)
        } else {
            http.Error(w, "db query error", http.StatusInternalServerError)
        }
    }
    return i, err
}

func DetailsUser(w http.ResponseWriter, conn *pgxpool.Pool, email string) (i AllUser, err error) {
    err = conn.QueryRow(context.Background(),
        "SELECT user_id, username, email FROM users WHERE email=$1", email).
        Scan(&i.User_id, &i.Username, &i.Email)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            http.Error(w, "user not found", http.StatusNotFound)
        } else {
            http.Error(w, "db query error", http.StatusInternalServerError)
        }
    }
    return i, err
}