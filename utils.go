package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const favoritesFile = "favorites.json"

// saveToFavorites saves a quote to the favorites file
func saveToFavorites(quote Quote) error {
	favorites, err := loadFavorites()
	if err != nil {
		// If file doesn't exist or is corrupted, start fresh
		favorites = &Favorites{Quotes: []Quote{}}
	}
	
	// Check if quote already exists to avoid duplicates
	for _, existingQuote := range favorites.Quotes {
		if existingQuote.Content == quote.Content && 
		   existingQuote.Character.Name == quote.Character.Name && 
		   existingQuote.Anime.Name == quote.Anime.Name {
			fmt.Println("💡 This quote is already in your favorites!")
			return nil
		}
	}
	
	// Add the new quote
	favorites.Quotes = append(favorites.Quotes, quote)
	
	// Save to file
	data, err := json.MarshalIndent(favorites, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal favorites: %w", err)
	}
	
	if err := os.WriteFile(favoritesFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write favorites file: %w", err)
	}
	
	fmt.Println("✅ Quote saved to favorites!")
	return nil
}

// loadFavorites loads the favorites from the JSON file
func loadFavorites() (*Favorites, error) {
	data, err := os.ReadFile(favoritesFile)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist, return empty favorites
			return &Favorites{Quotes: []Quote{}}, nil
		}
		return nil, fmt.Errorf("failed to read favorites file: %w", err)
	}
	
	var favorites Favorites
	if err := json.Unmarshal(data, &favorites); err != nil {
		return nil, fmt.Errorf("failed to parse favorites JSON: %w", err)
	}
	
	return &favorites, nil
}

// removeFromFavorites removes a quote from favorites by index
func removeFromFavorites(index int) error {
	favorites, err := loadFavorites()
	if err != nil {
		return err
	}
	
	if index < 0 || index >= len(favorites.Quotes) {
		return fmt.Errorf("invalid index: %d", index)
	}
	
	// Remove the quote at the specified index
	favorites.Quotes = append(favorites.Quotes[:index], favorites.Quotes[index+1:]...)
	
	// Save updated favorites
	data, err := json.MarshalIndent(favorites, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal favorites: %w", err)
	}
	
	if err := os.WriteFile(favoritesFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write favorites file: %w", err)
	}
	
	return nil
}
