package main

type jokes struct {
	ID     int    `json:"id"`
	Type   string `json:"type"`
	Setup  string `json:"setup"`
	Punchl string `json:"punchline"`
}

type RonSwan struct {
	Quote string `json:"quote"`
}
