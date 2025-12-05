package main

import "net/http"

// this func signature has to be used if you want to define http handler in a way go expects
func handlerReadiness(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, 200, struct{}{})
}