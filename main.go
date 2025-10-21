package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", Dashboard)
	mux.HandleFunc("/download", Download)

	fmt.Println("Starting server on port :8080")
	http.ListenAndServe("0.0.0.0:8080", mux)
}

func Dashboard(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func Download(w http.ResponseWriter, r *http.Request) {
	file, err := os.Open("example.pdf")

	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=example.pdf")
	w.WriteHeader(http.StatusOK)

	io.Copy(w, file)
}
