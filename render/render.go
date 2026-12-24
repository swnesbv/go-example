// Package render кэширует разобранные наборы шаблонов.
package render

import (
	htmltemplate "html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	texttemplate "text/template"
)

var (
	htmlCache sync.Map // key -> *htmltemplate.Template
	textCache sync.Map // key -> *texttemplate.Template
)

// TPL_RELOAD=1 отключает кэш в режиме разработки.
var reload = os.Getenv("TPL_RELOAD") != ""

// Page разбирает (однократно) набор файлов и выполняет HTML-шаблон "base".
// Используется html/template — контекстное экранирование сохраняется.
func Page(w http.ResponseWriter, data any, files ...string) {
	key := strings.Join(files, "|")
	var tpl *htmltemplate.Template
	if t, ok := htmlCache.Load(key); ok && !reload {
		tpl = t.(*htmltemplate.Template)
	} else {
		var err error
		tpl, err = htmltemplate.ParseFiles(files...)
		if err != nil {
			log.Printf("render: parse: %v", err)
			http.Error(w, "template parse error", http.StatusInternalServerError)
			return
		}
		if !reload {
			htmlCache.Store(key, tpl)
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tpl.ExecuteTemplate(w, "base", data); err != nil {
		log.Printf("render: execute: %v", err)
	}
}

// XML выполняет текстовый шаблон (sitemap.xml) с правильным Content-Type.
func XML(w http.ResponseWriter, data any, file string) {
	var tpl *texttemplate.Template
	if t, ok := textCache.Load(file); ok && !reload {
		tpl = t.(*texttemplate.Template)
	} else {
		var err error
		tpl, err = texttemplate.ParseFiles(file)
		if err != nil {
			log.Printf("render: parse: %v", err)
			http.Error(w, "template parse error", http.StatusInternalServerError)
			return
		}
		if !reload {
			textCache.Store(file, tpl)
		}
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	if err := tpl.Execute(w, data); err != nil {
		log.Printf("render: execute: %v", err)
	}
}