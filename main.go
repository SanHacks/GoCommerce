/*
 * Copyright (c) 2023.
 */

package main

import (
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	_ "go/ast"
	_ "go/types"
	"log"
	"main/cronWorkers"
	"net/http"
	"os"
	"os/exec"
)

func main() {
	//testUtils()
	router := mux.NewRouter()
	platfomrRouter(router)
	//TODO:: ADD TEMPLATES HERE
	tmpl, platform, products, inventory, integration, searchEngine, product, channels, multiChannel, reports,
		businessRules, notifications, templatesDesign, templateScheduler := templates()

	templateHandler(tmpl, platform, products, inventory, integration, searchEngine, product, channels, multiChannel,
		reports, businessRules, notifications, templatesDesign, templateScheduler)

	http.Handle("/", router)
	port := openPort()
	//TODO:: ADD CRON JOBS HERE
	cronWorkers.RunCron()
	//Check if DB exists if not create it and run migrations
	//run bash script to prompt user to enter db credentials if they don't exist

	log.Printf("Listening on port %s", port)
	log.Printf("🚀🚀🚀🚀Gundo🚀🚀🚀🚀")
	log.Printf("Open http://localhost:%s/platform in the browser", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), nil))

}

func SetupScripts() {
	RunBashScript()
	//RunBashScript(SetupPlatform)
	//Record if the setup scripts have finished running and don't run them again
	fmt.Println("Setup scripts have finished running.")
}

func RunBashScript() {
	cmd2 := exec.Command("bash", "slize.sh")
	if err := cmd2.Run(); err != nil {

	}
}

// Opens Up The Port 8085, although it can get changed by the PORT env variable
func openPort() string {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
		log.Printf("Enojy! %s", port)
	}

	return port
}
