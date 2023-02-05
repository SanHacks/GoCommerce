package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

/*
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, you've requested: %s\n", r.URL.Path)
	})
*/
func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	_, err := fmt.Fprint(w, getValues(), "\n"+"Requested URL IS :"+r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}

	//fs := http.FileServer(http.Dir("static/"))
	//http.Handle("/static/", http.StripPrefix("/static/", fs))

}

func apiHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, apiResponse())
	inStuff := User{
		Firstname: "John",
		Lastname:  "Doe",
		Age:       25,
	}

	json.NewEncoder(w).Encode(inStuff)
	log.Println(json.NewEncoder(w).Encode(inStuff))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, MagentoGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func productHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, "Requested URL IS :"+r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}
func imageHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, GeneratorResponse())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func ecwidHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, EcwidGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func magentoHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, MagentoGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func woocommerceHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, WoocommerceGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func WoocommerceGenerator() any {
	return nil

}

func shopifyHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, ShopifyGenerator())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func ShopifyGenerator() any {
	return nil
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprint(w, "Requested URL IS :"+r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}
