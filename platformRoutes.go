package main

import "github.com/gorilla/mux"

// ROUTES FOR PLATFORMS
// THIS IS WHERE THE ROUTES FOR THE PLATFORMS ARE DEFINED
// THESE ROUTES ARE USED TO CALL THE FUNCTIONS IN THE PLATFORMS HANDLERS
// ALL THE METHODS ARE DEFINED IN THE PLATFORMS HANDLERS , THE ROUTES ARE JUST USED TO CALL THE FUNCTIONS
func platfomrRouter(router *mux.Router) {
	router.HandleFunc("/", indexHandler)
	router.HandleFunc("/api", apiHandler).Methods("GET")
	router.HandleFunc("/search", imageHandler).Methods("GET")
	router.HandleFunc("/api/products", productHandler)
	router.HandleFunc("/webhooks", webhookHandler).Methods("POST")
	router.HandleFunc("/api/ecwid", ecwidHandler)
	router.HandleFunc("/api/woocommerce", woocommerceHandler)
	router.HandleFunc("/api/shopify", shopifyHandler)
	//router.HandleFunc("/api/listen", listenerHandler)
	router.HandleFunc("/ecwidtoken", AuthHandler)
	router.HandleFunc("/tokenhandler", AccessTokenHandler).Methods("POST")
	router.HandleFunc("/api/magento", magentoHandler)
	router.HandleFunc("/api/{name}", apiHandler)
	router.HandleFunc("/api/{name}/{id}", apiHandler)
	router.HandleFunc("/api/{product}/{id}/{name}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}/{description}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}/{description}/{image}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}/{description}/{image}/{category}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}/{description}/{image}/{category}/{tags}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}/{description}/{image}/{category}/{tags}/{date}", productsHandler)
}
