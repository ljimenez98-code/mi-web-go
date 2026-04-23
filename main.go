package main

import (
	"fmt"
	"log"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang='es'>
<head>
  <meta charset='UTF-8'>
  <title>Mi Web UOC</title>
</head>
<body>
  <h1>Soy alumno de la UOC</h1>
  <p>Primera aplicación web con Go y Docker.</p>
  <img src='/logo.png' alt='Logo UOC'>
</body>
</html>`
	fmt.Fprint(w, html)
}

func imageHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "logo.png")
}

func main() {
	http.HandleFunc("/", handler)
	http.HandleFunc("/logo.png", imageHandler)
	fmt.Println("Servidor arrancado en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}