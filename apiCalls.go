package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
)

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

func GenerateImage(PromptIn string) string {

	url := "https://api.openai.com/v1/images/generations"
	method := "POST"

	payload := strings.NewReader(`{
    "prompt": "` + PromptIn + `",
    "n": 1,
    "size": "512x512"
  }`)

	client := &http.Client{}
	req, err := http.NewRequest(method, url, payload)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", "Bearer "+OpenAIkey)

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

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

// make a request to the api and return the response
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
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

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

func GetAkeneoProducts() {

	url := "https://buco-steinhoff.cloud.akeneo.com/api/rest/v1/products?page=3&limit=20"
	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		fmt.Println(err)
		return
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", "Bearer MDM5Nzk3YzVmM2VlYzA0ODU5OGIwMjkxNzgxZTExNzE5NzhjOWIzZjk0MzkyYzIyM2RhMDJjZjM3NzUwODk3NQ")
	req.Header.Add("Cookie", "")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(body))
}

func getEcwidProducts() string {

	url := "https://app.ecwid.com/api/v3/89333371/products"
	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Authorization", "Bearer "+EcwidToken)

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

func getEcwidOrders() string {

	url := "https://app.ecwid.com/api/v3/89333371/orders"
	method := "GET"
	//
	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Authorization", "Bearer "+EcwidToken)

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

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

// GET PRODUCTS FROM MAGENTO
func getMagentoProducts() string {

	url := magentoBaseUrl + "/default/rest/V1/products?searchCriteria[sortOrders][][direction]=" +
		"desc&searchCriteria[pageSize]=100"
	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)
	log.Println(req)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Accept-Encoding", "application/json")
	req.Header.Add("Authorization", MagentoStore)

	res, err := client.Do(req)
	log.Println(res)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Println(err)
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

func getAkeneoProducts() string {

	url := magentoBaseUrl + "/default/rest/V1/products?searchCriteria[sortOrders][][direction]=" +
		"desc&searchCriteria[pageSize]=100"
	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)
	log.Println(req)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Accept-Encoding", "application/json")
	req.Header.Add("Authorization", MagentoStore)

	res, err := client.Do(req)
	log.Println(res)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Println(err)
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

func getMagentoOrders() string {

	url := "http://127.0.0.1:84/malastyres/rest/V1/orders?searchCriteria[pageSize]=1000&searchCriteria[sortOrders][][direction]=desc"
	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Authorization", "Bearer pgxjykighgh9jnmw0mejttvckkjcavix")
	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		log.Println("this is wehere everything is supposed to go and this....")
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

/*
func getMagentoOrders() string {

		url := "http://127.0.0.1:84/malastyres/pub/rest/V1/orders?searchCriteria%5BpageSize%5D=1000"
		method := "GET"

		client := &http.Client{}
		req, err := http.NewRequest(method, url, nil)

		if err != nil {
			fmt.Println(err)
			return ""
		}
		req.Header.Add("Accept-Encoding", "application/json")
		req.Header.Add("Authorization", MagentoStore)

		res, err := client.Do(req)
		if err != nil {
			fmt.Println(err)
			return ""
		}
		defer func(Body io.ReadCloser) {
			err := Body.Close()
			if err != nil {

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
*/
func getWixInventory() string {
	url := "https://www.wixapis.com/stores/v1/products/query"
	method := "POST"

	payload := strings.NewReader(`{}`)

	client := &http.Client{}
	req, err := http.NewRequest(method, url, payload)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", WixStore)
	req.Header.Add("Cookie", "XSRF-TOKEN=1675796066|GdCAx78xhYpk")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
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

func pushToParty(Payload any) any {
	url := "https://8390956f-c00b-497d-8742-87b1d6305bd2.mock.pstmn.io/api/push"
	method := "POST"

	bodyLoaded, err := json.Marshal(Payload)

	client := &http.Client{}
	req, err := http.NewRequest(method, url, bytes.NewReader(bodyLoaded))

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", "g7gfhH8UgGXYfVTAypAr08ytMWcc2NCj7MrL7htCCwE.eyJpbnN0YW5jZUlkIjoiZGU3ZTQ1Y2QtNjNhYi00MWFhLWE1ODgtMTRlYTJmYjBkZmNiIiwiYXBwRGVmSWQiOiIyMmJlZjM0NS0zYzViLTRjMTgtYjc4Mi03NGQ0MDg1MTEyZmYiLCJtZXRhU2l0ZUlkIjoiZGU3ZTQ1Y2QtNjNhYi00MWFhLWE1ODgtMTRlYTJmYjBkZmNiIiwic2lnbkRhdGUiOiIyMDIzLTAyLTA5VDA5OjI1OjA4LjU4M1oiLCJ1aWQiOiJmMjY2OTdmMC0zYjBiLTQ2Y2EtYThkYi1lMDkwODM2ZGE5NTAiLCJwZXJtaXNzaW9ucyI6Ik9XTkVSIiwiZGVtb01vZGUiOmZhbHNlLCJzaXRlT3duZXJJZCI6ImYyNjY5N2YwLTNiMGItNDZjYS1hOGRiLWUwOTA4MzZkYTk1MCIsInNpdGVNZW1iZXJJZCI6ImYyNjY5N2YwLTNiMGItNDZjYS1hOGRiLWUwOTA4MzZkYTk1MCIsImV4cGlyYXRpb25EYXRlIjoiMjAyMy0wMi0wOVQxMzoyNTowOC41ODNaIiwibG9naW5BY2NvdW50SWQiOiJmMjY2OTdmMC0zYjBiLTQ2Y2EtYThkYi1lMDkwODM2ZGE5NTAifQ")
	req.Header.Add("Cookie", "XSRF-TOKEN=1675796066|GdCAx78xhYpk")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
		}
	}(res.Body)

	_, err = ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	//fmt.Println(string(body))

	return "" /*string(body)*/
}

func getEcwidCode() string {
	url := "https://my.ecwid.com/api/oauth/authorize?client_id=custom-app-89333371-1&response_type=code&scope=update_catalog%20public_storefront%20read_catalog,%20update_orders%20create_catalog%20read_store_profile%20read_orders"
	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Cookie", "lang=en")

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

// GET ECWID ACCESS TOKEN FROM CODE AND STORE IN DB FOR LATER USE
// https://my.ecwid.com/api/oauth/token?client_id={client_id}&client_secret={client_secret}&code={code}&redirect_uri={redirect_uri}&grant_type=authorization_code
func getAccessToken(code string) []byte {
	//GET https://my.ecwid.com/api/oauth/token?client_id={client_id}&client_secret={client_secret}&code={code}&redirect_uri={redirect_uri}&grant_type=authorization_code
	url := "https://my.ecwid.com/api/oauth/token?client_id=custom-app-89333371-1&client_secret=secret_SAcMg15QWLpdRHrCbgvtrngQPBvEMnME&code=" + code + "&redirect_uri=https://magentoecwid.test&grant_type=authorization_code"
	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		fmt.Println(err)
		return []byte("")
	}

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return []byte("")
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(res.Body)

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return []byte("")
	}
	fmt.Println(string(body))
	return body
}

// GET Wix Authorization Code
// token (required during installation from Wix only): The token you received as a query parameter to the App URL. We use it to keep track of users as they go through the OAuth flow.
// appId: Your App ID, as defined in the Wix Developers Center.
// redirectUrl: One of the redirect URLs you defined in the Wix Developers Center. You may define a separate redirect URL for each workflow (e.g., from the App Market and from your platform).
// state (optional): You can add a unique string to identify users that were authenticated in the previous step. This is how you'll identify the user when we send them to your redirect URL.
// func getWixGrantCode() {
//
// }
// Make call to Shopify to get products and return as JSON
func getShopifyProducts() string {
	url := "https://mulalo-6254.myshopify.com/admin/api/2022-07/products.json"
	method := "GET"

	client := &http.Client{}
	req, err := http.NewRequest(method, url, nil)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("X-Shopify-Access-Token", ShopifyAdminToken)

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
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

// TODO::Step 3, Now Get and Map all the payload required data. Final Stage
func getWixTokens(wixCode string) string {
	url := "https://www.wixapis.com/oauth/access"
	method := "POST"

	payload := bodyPayload{
		GrantType:    "authorization_code",
		ClientId:     WixClientId,
		Code:         wixCode,
		ClientSecret: WixClientSecret,
	}

	bodyLoaded, err := json.Marshal(payload)

	log.Println("PAYLOAD: ", bodyLoaded)
	client := &http.Client{}
	req, err := http.NewRequest(method, url, bytes.NewReader(bodyLoaded))

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Content-Type", "application/json")

	res, err := client.Do(req)

	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
		}
	}(res.Body)

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	fmt.Println("BODY: ", string(body))
	log.Println("REQ: ", req)

	var Tokens WixOauth
	err = json.Unmarshal(body, &Tokens)
	if err != nil {
		log.Println("ERROR: ", err)
		return ""
	}
	err = saveTokens(err, Tokens)
	if err != nil {
		panic(err.Error())
	} else {
		log.Println("Tokens stored in database")
		log.Println("Tokens: ", Tokens)
	}

	return string(body)
}

func getShopifyTokens() string {
	//The merchant makes a request to install the app.
	//
	//The app redirects to Shopify to load the OAuth grant screen and requests the merchant to authorize the required scopes.
	//
	//The merchant authorizes the app by consenting to the requested scopes.
	//
	//The app receives an authorization grant. This is a temporary credential representing the authorization.
	//
	//The app requests an access token by authenticating with Shopify and presenting the authorization grant.
	//
	//Shopify authenticates the app, validates the authorization grant, and then issues and returns an access token. The app can now request data from Shopify.
	//
	//The app uses the access token to make requests to the Shopify API.
	//
	//Shopify validates the access token and returns the requested data.
	url := "https://mulalo-6254.myshopify.com/admin/oauth/access_token"
	method := "POST"

	payload := shopifyPayload{
		//GrantType:    "authorization_code",
		ClientId:     ShopifyClientId,
		ClientSecret: ShopifyClientSecret,
		ApiKey:       ShopifyApiKey, //Code:         shopifyCode,
	}

	bodyLoaded, err := json.Marshal(payload)

	log.Println("PAYLOAD: ", bodyLoaded)
	client := &http.Client{}
	req, err := http.NewRequest(method, url, bytes.NewReader(bodyLoaded))

	if err != nil {
		fmt.Println(err)
		return ""
	}
	req.Header.Add("Content-Type", "application/json")
	//req.Header.Add("X-Shopify-Access-Token", ShopifyAdminToken)

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Println("ERROR: ", err)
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
