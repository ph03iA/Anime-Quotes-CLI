package main

// APIResponse represents the response structure from the API
type APIResponse struct {
	Status string `json:"status"`
	Data   Quote  `json:"data"`
}

// Quote represents an anime quote with its metadata
type Quote struct {
	Content   string    `json:"content"`
	Anime     AnimeInfo `json:"anime"`
	Character CharInfo  `json:"character"`
}

// AnimeInfo represents anime information
type AnimeInfo struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	AltName string `json:"altName"`
}

// CharInfo represents character information
type CharInfo struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Favorites represents the collection of saved favorite quotes
type Favorites struct {
	Quotes []Quote `json:"quotes"`
}
