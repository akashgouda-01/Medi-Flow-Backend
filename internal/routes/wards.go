package routes

import "net/http"

// Example handler function
func WardsHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Wards endpoint"))
}
