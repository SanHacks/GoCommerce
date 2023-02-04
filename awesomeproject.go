package main

import (
	"encoding/json"
	"fmt"
	_ "go/ast"
	_ "go/types"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	var removesBob = "Bob_5352_21"
	var stripped = removeBob(removesBob)

	fmt.Println(stripped)
	router := http.NewServeMux()
	router.HandleFunc("/", indexHandler)
	http.Handle("/", router)
	port := lookOut()

	log.Printf("Listening on port %s", port)
	log.Printf("Open http://localhost:%s in the browser", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), nil))

}

func lookOut() string {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
		log.Printf("Defaulting to port %s", port)
	}
	return port
}

func stuff() any {
	//request to some api
	//return response
	conn := &http.Client{}
	req, err := http.NewRequest("GET", "https://api.github.com/users/sanhacks", nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	resp, err := conn.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(resp.Body)
	return resp

}
func jokesOnYou() string {

	url := "https://official-joke-api.appspot.com/random_joke"
	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println(err)
		}
	}(res.Body)

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	fmt.Println(string(body))
	return string(body)
}

type jokes struct {
	ID     int    `json:"id"`
	Type   string `json:"type"`
	Setup  string `json:"setup"`
	Punchl string `json:"punchline"`
}

type RonSwan struct {
	Quote string `json:"quote"`
}

func ronSwanson() string {

	url := "https://ron-swanson-quotes.herokuapp.com/v2/quotes"
	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	fmt.Println(string(body))
	return string(body)
}

func displayRonSwanson() string {
	var ron RonSwan
	err := json.Unmarshal([]byte(ronSwanson()), &ron)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(ron.Quote)
	var hisQuote = "Ron Swanson: " + ron.Quote

	return hisQuote
}

// Remove the service code from the
func removeBob(Bob string) string {
	return strings.TrimPrefix(Bob, "Bob_")
}
