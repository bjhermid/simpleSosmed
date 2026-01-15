package main

import "net/http"

//Check if our API is health

func  (app *application) healthCheckHandler (w http.ResponseWriter, r *http.Request){
	w.Write([]byte("oke"))
}