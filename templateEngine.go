package main

import (
	"html/template"
)

func templates() (*template.Template, *template.Template, *template.Template, *template.Template, *template.Template, *template.Template, *template.Template) {
	tmpl := template.Must(template.ParseFiles("frontend/index.html"))
	platform := template.Must(template.ParseFiles("frontend/channels.html"))
	products := template.Must(template.ParseFiles("frontend/sync.html"))
	inventory := template.Must(template.ParseFiles("frontend/inventory.html"))
	integration := template.Must(template.ParseFiles("frontend/authentication.html"))
	searchEngine := template.Must(template.ParseFiles("frontend/search.html"))
	product := template.Must(template.ParseFiles("frontend/product.html"))
	return tmpl, platform, products, inventory, integration, searchEngine, product
}
