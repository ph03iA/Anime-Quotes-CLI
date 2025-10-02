package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("🎌 Welcome to Anime Quote Fetcher! 🎌")
	fmt.Println("=====================================")
	fmt.Println("💡 Note: Please wait a moment between requests to avoid rate limiting")
	fmt.Println()

	for {
		displayMenu()
		choice := getChoice()
		
		switch choice {
		case 1:
			getRandomQuote()
		case 2:
			getRandomQuoteByAnime()
		case 3:
			getRandomQuoteByCharacter()
		case 4:
			searchByAnime()
		case 5:
			searchByCharacter()
		case 6:
			viewFavorites()
		case 7:
			fmt.Println("Thanks for using Anime Quote Fetcher! 👋")
			return
		default:
			fmt.Println("Invalid choice. Please try again.")
		}
		
		fmt.Println("\nPress Enter to continue...")
		bufio.NewReader(os.Stdin).ReadBytes('\n')
	}
}

func displayMenu() {
	fmt.Println("\n📋 Choose an option:")
	fmt.Println("1. 🎲 Get Random Quote")
	fmt.Println("2. 🎲 Get Random Quote by Anime")
	fmt.Println("3. 🎲 Get Random Quote by Character")
	fmt.Println("4. 🎬 Search by Anime (Multiple Quotes)")
	fmt.Println("5. 👤 Search by Character (Multiple Quotes)")
	fmt.Println("6. ❤️  View Favorites")
	fmt.Println("7. 🚪 Exit")
	fmt.Print("\nEnter your choice (1-7): ")
}

func getChoice() int {
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	
	choice, err := strconv.Atoi(input)
	if err != nil {
		return -1
	}
	
	return choice
}

func getRandomQuote() {
	fmt.Println("\n🎲 Fetching a random quote...")
	
	quote, err := fetchRandomQuote()
	if err != nil {
		fmt.Printf("❌ Error fetching quote: %v\n", err)
		return
	}
	
	displayQuote(*quote)
	
	// Ask if user wants to save as favorite
	if askToSaveFavorite() {
		saveToFavorites(*quote)
	}
}

func getRandomQuoteByAnime() {
	fmt.Print("\n🎬 Enter anime name: ")
	reader := bufio.NewReader(os.Stdin)
	anime, _ := reader.ReadString('\n')
	anime = strings.TrimSpace(anime)
	
	if anime == "" {
		fmt.Println("❌ Please enter a valid anime name.")
		return
	}
	
	fmt.Printf("🎲 Fetching a random quote from %s...\n", anime)
	
	quote, err := fetchRandomQuoteByAnime(anime)
	if err != nil {
		fmt.Printf("❌ Error fetching quote: %v\n", err)
		return
	}
	
	displayQuote(*quote)
	
	// Ask if user wants to save as favorite
	if askToSaveFavorite() {
		saveToFavorites(*quote)
	}
}

func getRandomQuoteByCharacter() {
	fmt.Print("\n👤 Enter character name: ")
	reader := bufio.NewReader(os.Stdin)
	character, _ := reader.ReadString('\n')
	character = strings.TrimSpace(character)
	
	if character == "" {
		fmt.Println("❌ Please enter a valid character name.")
		return
	}
	
	fmt.Printf("🎲 Fetching a random quote from %s...\n", character)
	
	quote, err := fetchRandomQuoteByCharacter(character)
	if err != nil {
		fmt.Printf("❌ Error fetching quote: %v\n", err)
		return
	}
	
	displayQuote(*quote)
	
	// Ask if user wants to save as favorite
	if askToSaveFavorite() {
		saveToFavorites(*quote)
	}
}

func searchByAnime() {
	fmt.Print("\n🎬 Enter anime name: ")
	reader := bufio.NewReader(os.Stdin)
	anime, _ := reader.ReadString('\n')
	anime = strings.TrimSpace(anime)
	
	if anime == "" {
		fmt.Println("❌ Please enter a valid anime name.")
		return
	}
	
	fmt.Printf("🔍 Searching for quotes from %s...\n", anime)
	
	quotes, err := fetchQuotesByAnime(anime)
	if err != nil {
		fmt.Printf("❌ Error fetching quotes: %v\n", err)
		return
	}
	
	if len(quotes) == 0 {
		fmt.Printf("😞 No quotes found for anime: %s\n", anime)
		return
	}
	
	fmt.Printf("📚 Found %d quote(s) from %s:\n\n", len(quotes), anime)
	for i, quote := range quotes {
		fmt.Printf("%d. ", i+1)
		displayQuote(quote)
		fmt.Println()
	}
}

func searchByCharacter() {
	fmt.Print("\n👤 Enter character name: ")
	reader := bufio.NewReader(os.Stdin)
	character, _ := reader.ReadString('\n')
	character = strings.TrimSpace(character)
	
	if character == "" {
		fmt.Println("❌ Please enter a valid character name.")
		return
	}
	
	fmt.Printf("🔍 Searching for quotes from %s...\n", character)
	
	quotes, err := fetchQuotesByCharacter(character)
	if err != nil {
		fmt.Printf("❌ Error fetching quotes: %v\n", err)
		return
	}
	
	if len(quotes) == 0 {
		fmt.Printf("😞 No quotes found for character: %s\n", character)
		return
	}
	
	fmt.Printf("📚 Found %d quote(s) from %s:\n\n", len(quotes), character)
	for i, quote := range quotes {
		fmt.Printf("%d. ", i+1)
		displayQuote(quote)
		fmt.Println()
	}
}

func viewFavorites() {
	favorites, err := loadFavorites()
	if err != nil {
		fmt.Printf("❌ Error loading favorites: %v\n", err)
		return
	}
	
	if len(favorites.Quotes) == 0 {
		fmt.Println("💔 No favorite quotes saved yet.")
		return
	}
	
	fmt.Printf("\n❤️  Your Favorite Quotes (%d saved):\n\n", len(favorites.Quotes))
	for i, quote := range favorites.Quotes {
		fmt.Printf("%d. ", i+1)
		displayQuote(quote)
		fmt.Println()
	}
}

func displayQuote(quote Quote) {
	fmt.Printf("💬 \"%s\"\n", quote.Content)
	fmt.Printf("👤 %s from %s\n", quote.Character.Name, quote.Anime.Name)
}

func askToSaveFavorite() bool {
	fmt.Print("\n💾 Save this quote to favorites? (y/n): ")
	reader := bufio.NewReader(os.Stdin)
	response, _ := reader.ReadString('\n')
	response = strings.TrimSpace(strings.ToLower(response))
	
	return response == "y" || response == "yes"
}
