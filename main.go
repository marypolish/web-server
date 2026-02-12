package main

import (
	"fmt"
	"html"
	"log"
	"net/http"
)

func energyHandler(w http.ResponseWriter, r *http.Request) {
	// Логування запиту у консоль
	log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)

	// Обробка параметрів URL
	params := r.URL.Query()
	section := params.Get("section")
	if section == "" {
		section = "загальний огляд"
	}
	user := params.Get("user")
	if user == "" {
		user = "Користувач"
	}
	section = html.EscapeString(section)
	user = html.EscapeString(user)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// Генерація HTML-сторінки через fmt.Fprintf
	fmt.Fprintf(w, "<!DOCTYPE html>\n")
	fmt.Fprintf(w, "<html lang=\"uk\">\n<head>\n")
	fmt.Fprintf(w, "<meta charset=\"UTF-8\">\n")
	fmt.Fprintf(w, "<title>Система енергоспоживання</title>\n")
	fmt.Fprintf(w, "</head>\n<body>\n")
	fmt.Fprintf(w, "<h1>Система енергоспоживання</h1>\n")
	fmt.Fprintf(w, "<p>Вітаємо, <strong>%s</strong>.</p>\n", user)
	fmt.Fprintf(w, "<p>Розділ: <em>%s</em>.</p>\n", section)
	fmt.Fprintf(w, "<p>Поточне споживання: 124.5 МВт. Резерв: +6.7%%.</p>\n")
	fmt.Fprintf(w, "</body>\n</html>\n")
}

func main() {
	http.HandleFunc("/", energyHandler)

	addr := "localhost:8080"
	log.Printf("Сервер запущено: http://%s", addr)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("помилка сервера: %v", err)
	}
}
