package main

import (
	"html/template"
)

func templates() (*template.Template, *template.Template, *template.Template, *template.Template, *template.Template,
	*template.Template, *template.Template, *template.Template, *template.Template, *template.Template,
	*template.Template, *template.Template, *template.Template, *template.Template) {
	tmpl := template.Must(template.ParseFiles("frontend/index.html"))

	platform := template.Must(template.ParseFiles("frontend/channels.html"))

	products := template.Must(template.ParseFiles("frontend/sync.html"))

	inventory := template.Must(template.ParseFiles("frontend/inventory.html"))

	integration := template.Must(template.ParseFiles("frontend/authentication.html"))

	searchEngine := template.Must(template.ParseFiles("frontend/search.html"))

	product := template.Must(template.ParseFiles("frontend/product.html"))

	channels := template.Must(template.ParseFiles("frontend/template.html"))

	multiChannel := template.Must(template.ParseFiles("frontend/multiChannels.html"))

	reports := template.Must(template.ParseFiles("frontend/reports.html"))

	businessRules := template.Must(template.ParseFiles("frontend/rules.html"))

	notifications := template.Must(template.ParseFiles("frontend/notifications.html"))

	templatesDesign := template.Must(template.ParseFiles("frontend/templates.html"))

	templateScheduler := template.Must(template.ParseFiles("frontend/scheduler.html"))

	return tmpl, platform, products, inventory, integration, searchEngine, product, channels, multiChannel, reports,
		businessRules, notifications, templatesDesign, templateScheduler
}
