package options

import (
    "errors"
    "net/http"
    "os"
    "path/filepath"
    "slices"
    "strconv"
)

func OkBool(a, b int) bool { return a == b }

func InSlice(i int, list []int) bool { return slices.Contains(list, i) }

func DelFolder(path string) error {
    contents, err := filepath.Glob(path)
    if err != nil {
        return err
    }
    for _, item := range contents {
        if err := os.RemoveAll(item); err != nil {
            return err
        }
    }
    return nil
}

func ParseBool(str string) (bool, error) {
    switch str {
    case "1", "t", "T", "true", "TRUE", "True", "on", "yes", "ok":
        return true, nil
    case "", "0", "f", "F", "false", "FALSE", "False", "off", "no":
        return false, nil
    }
    return false, &strconv.NumError{Func: "ParseBool", Num: str, Err: strconv.ErrSyntax}
}

func IdUrl(w http.ResponseWriter, r *http.Request) (int, error) {
    id, err := strconv.Atoi(r.URL.Query().Get("id"))
    if err != nil || id < 1 {
        if err == nil {
            err = errors.New("options: id должен быть >= 1")
        }
        http.NotFound(w, r)
        return 0, err
    }
    return id, nil
}

// PsFormString: FIX(B) — возвращаем непустой (non-nil) слайс, чтобы INSERT писал '{}'.
func PsFormString(w http.ResponseWriter, r *http.Request, str string) ([]string, error) {
    if err := r.ParseForm(); err != nil {
        http.Error(w, "bad form: "+err.Error(), http.StatusBadRequest)
        return nil, err
    }
    return NonNil(r.Form[str]), nil
}