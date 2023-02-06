package main

import (
	"encoding/json"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	_ "go/ast"
	_ "go/types"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	//testUtils()
	router := mux.NewRouter()
	platfomrRouter(router)
	fs := http.FileServer(http.Dir("assets/"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	tmpl := template.Must(template.ParseFiles("frontend/index.html"))
	//404 page

	//onlines stores suitable routes
	http.HandleFunc("/aigen", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			tmpl.Execute(w, nil)
			return
		}

		details := search{
			Time:    time.Time{},
			QueryIn: r.FormValue("search"),
		}
		// do something with details
		_ = details
		//generateImage from submitted form query
		var imageURL = GenerateImage(details.QueryIn)
		//Log entry of all the search queries
		log.Println("Search Query: ", details.QueryIn)
		//display the image on the home page
		var imageOut GenerateImages
		getJsonValues := json.Unmarshal([]byte(imageURL), &imageOut)
		if getJsonValues != nil {
			log.Println("Error in Unmarshalling JSON")
		}
		//execute the template with the image
		//	imageData := imageOut.Data[0].Url
		//	err := tmpl.Execute(w, imageData)

		tmpl.Execute(w, struct {
			Success  bool
			ImageURL string
		}{Success: true, ImageURL: imageOut.Data[0].Url})
		log.Println("Image URL: ", imageURL)

	})
	http.Handle("/", router)
	port := lookOut()

	log.Printf("Listening on port %s", port)
	log.Printf("🚀🚀🚀🚀Gundo🚀🚀🚀🚀")
	log.Printf("Open http://localhost:%s in the browser", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), nil))

}

// This function displays the index page
func lookOut() string {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
		log.Printf("Enojoy! %s", port)
	}
	return port
}
