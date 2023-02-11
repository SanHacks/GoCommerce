package main

import (
	"github.com/gorilla/mux"
)

// ROUTES FOR PLATFORMS
// THIS IS WHERE THE ROUTES FOR THE PLATFORMS ARE DEFINED
// THESE ROUTES ARE USED TO CALL THE FUNCTIONS IN THE PLATFORMS HANDLERS
// ALL THE METHODS ARE DEFINED IN THE PLATFORMS HANDLERS , THE ROUTES ARE JUST USED TO CALL THE FUNCTIONS
func platfomrRouter(router *mux.Router) {
	//PLATFORM
	router.HandleFunc("/", indexHandler)
	router.HandleFunc("/api", apiHandler).Methods("GET")
	router.HandleFunc("/search", imageHandler).Methods("GET")
	router.HandleFunc("/api/products", productHandler)
	router.HandleFunc("/webhooks", webhookHandler).Methods("POST")
	router.HandleFunc("/api/push", pushHandler)
	//TODO: Handle New Routes
	router.HandleFunc("/platform/login", mainHandler).Methods("POST")
	router.HandleFunc("/platform/logout", mainHandler)
	router.HandleFunc("/platform/home", mainHandler)
	router.HandleFunc("/platform/channels", mainHandler)
	router.HandleFunc("/platform/channel", mainHandler)
	router.HandleFunc("/platform/settings", mainHandler)
	router.HandleFunc("/platform/signup", mainHandler)
	router.HandleFunc("/platform/channels/ecwid", mainHandler)
	router.HandleFunc("/platform/channels/magento", mainHandler)
	router.HandleFunc("/platform/channels/shopify", mainHandler)
	router.HandleFunc("/platform/channels/wix", mainHandler)
	router.HandleFunc("/platform/channels/template/{id}/{channel}", mainHandler)

	//ECWID
	router.HandleFunc("/api/ecwid", EcwidHandler)
	//WOO
	router.HandleFunc("/api/woocommerce", woocommerceHandler)

	//Shopify
	router.HandleFunc("/api/shopify", shopifyHandler)
	//router.HandleFunc("/api/listen", listenerHandler)
	router.HandleFunc("/ecwidtoken", AuthHandler)
	//MAGENTO
	router.HandleFunc("/tokenhandler", AccessTokenHandler).Methods("POST")
	router.HandleFunc("/api/magento", magentoHandler)
	router.HandleFunc("/api/magento/orders", MagentoOrderHandler)

	//WIX
	router.HandleFunc("/api/wix", wixHandler)

}
