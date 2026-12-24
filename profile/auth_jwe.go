package profile

import (
    "crypto/rand"
    "crypto/rsa"
    "crypto/sha256"
    "crypto/x509"
    "encoding/base64"
    "encoding/json"
    "encoding/pem"
    "log"
    "net/http"
    "os"
    "path/filepath"

    "m/connect"
    "m/render"
)

func Auth(w http.ResponseWriter, r *http.Request) {
    loginTpl := []string{"./tpl/navbar.html", "./tpl/auth/login.html", "./tpl/base.html"}

    switch r.Method {
    case http.MethodGet:
        render.Page(w, nil, loginTpl...)
    case http.MethodPost:
        email := r.FormValue("email")
        password := r.FormValue("password")

        pg, e := connect.ConnSql()
        if e != nil {
            http.Error(w, "db unavailable", http.StatusInternalServerError)
            return
        }
        uid, username, saved, verr := qCredentials(pg.Pool, email)
        if verr.Field != nil {
            render.Page(w, verr, loginTpl...)
            return
        }
        if !checkPass(password, saved) {
            render.Page(w, ValidError{Message: "Неверный email или пароль", Class: "danger"}, loginTpl...)
            return
        }

        list, err := json.Marshal(EnClaims{User_id: uid, Email: email, Username: username})
        if err != nil {
            http.Error(w, "marshal error", http.StatusInternalServerError)
            return
        }

        a, err := rsa.GenerateKey(rand.Reader, 2048)
        if err != nil {
            http.Error(w, "keygen error", http.StatusInternalServerError)
            return
        }
        prv := rand.Text()

        path := filepath.Join(keyDir, email)
        if err := os.RemoveAll(path); err != nil {
            log.Printf("profile: remove old keys: %v", err)
        }
        if err := os.MkdirAll(path, 0o700); err != nil {
            http.Error(w, "mkdir error", http.StatusInternalServerError)
            return
        }
        privatePEM := pem.EncodeToMemory(&pem.Block{
            Type:  "RSA PRIVATE KEY",
            Bytes: x509.MarshalPKCS1PrivateKey(a),
        })
        if err := os.WriteFile(filepath.Join(path, prv+".pem"), privatePEM, 0o600); err != nil {
            http.Error(w, "write key error", http.StatusInternalServerError)
            return
        }

        b, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, &a.PublicKey, list, []byte("orders"))
        if err != nil {
            http.Error(w, "encrypt error", http.StatusInternalServerError)
            return
        }
        tokenstr := base64.StdEncoding.EncodeToString(b)

        for _, c := range []http.Cookie{
            {Name: "email", Value: email},
            {Name: "private", Value: prv},
            {Name: "auth", Value: tokenstr},
        } {
            c.Path = "/"
            c.MaxAge = 3600
            c.HttpOnly = true
            c.SameSite = http.SameSiteLaxMode
            http.SetCookie(w, &c)
        }
        http.Redirect(w, r, "/who-is-who", http.StatusSeeOther)
    default:
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}

func Authuser(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    cls := WhoisWho(w, r)
    if cls == nil {
        return
    }
    render.Page(w, cls, "./tpl/navbar.html", "./tpl/profile/auth_user.html", "./tpl/base.html")
}