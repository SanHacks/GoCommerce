/*
 * Copyright (c) 2023.
 */

package pageRouter

import (
	"html/template"
	"log"
	"net/http"
)

// PageRoutes Function to handle all the page routes
// Used to display the pages
// Example: /home, /login, /signup etc are all page routes which are handled by this function
// pageRoutes("/home", home, http.MethodGet)
func PageRoutes(route string, template *template.Template, requestType string) {
	http.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == requestType {
			// Template to display all the channels
			template.Execute(w, nil)
			log.Println("Page Route: ", route, " Loaded")
			log.Println("Request Type: ", requestType)
			log.Println("Request: ", r)
		}
	})
}
