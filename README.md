# 🎌 Anime Quotes CLI in Go

A beautiful CLI application built in Go that fetches random anime quotes from the [Animechan API](https://animechan.vercel.app/). Save your favorite quotes and search by anime or character!

## ✨ Features

- 🎲 **Random Quotes**: Get random anime quotes instantly
- 🎬 **Search by Anime**: Find quotes from your favorite anime
- 👤 **Search by Character**: Discover quotes from specific characters
- ❤️ **Favorites**: Save and manage your favorite quotes
- 🎨 **Beautiful CLI**: Clean, emoji-rich interface
- 💾 **Persistent Storage**: Your favorites are saved locally

## 🚀 Quick Start

### Prerequisites

- Go 1.19 or higher
- Internet connection (for API calls)

### Installation & Running

1. **Clone or download** this project to your local machine
2. **Navigate** to the project directory:
   ```bash
   cd anime-quote-fetcher
   ```
3. **Run** the application:
   ```bash
   go run .
   ```

That's it! The application will start and show you the main menu.

## 📖 Usage

When you run the application, you'll see a menu with these options:

```
🎌 Welcome to Anime Quote Fetcher! 🎌
=====================================

📋 Choose an option:
1. 🎲 Get Random Quote
2. 🎬 Search by Anime
3. 👤 Search by Character
4. ❤️  View Favorites
5. 🚪 Exit

Enter your choice (1-5):
```

### Menu Options Explained

1. **🎲 Get Random Quote**: Fetches a random anime quote and asks if you want to save it to favorites
2. **🎬 Search by Anime**: Enter an anime name (e.g., "Naruto", "One Piece") to get quotes from that anime
3. **👤 Search by Character**: Enter a character name (e.g., "Goku", "Naruto") to get quotes from that character
4. **❤️ View Favorites**: Shows all your saved favorite quotes
5. **🚪 Exit**: Closes the application

## 📁 Project Structure

```
anime-quote-fetcher/
├── main.go          # Entry point and CLI interface
├── models.go        # Data structures (Quote, Favorites)
├── api.go           # API communication functions
├── utils.go         # Utility functions (favorites management)
├── favorites.json   # Your saved favorite quotes (auto-created)
└── README.md        # This file
```

## 🔧 Building for Distribution

To create a standalone executable:

```bash
# For your current platform
go build -o anime-quote-fetcher .

# For Windows
GOOS=windows GOARCH=amd64 go build -o anime-quote-fetcher.exe .

# For Linux
GOOS=linux GOARCH=amd64 go build -o anime-quote-fetcher .

# For macOS
GOOS=darwin GOARCH=amd64 go build -o anime-quote-fetcher .
```

## 🎯 Example Usage

### Getting a Random Quote
```
🎲 Fetching a random quote...

💬 "I'm not gonna run away, I never go back on my word! That's my nindo: my ninja way!"
👤 Naruto Uzumaki from Naruto

💾 Save this quote to favorites? (y/n): y
✅ Quote saved to favorites!
```

### Searching by Anime
```
🎬 Enter anime name: One Piece

🔍 Searching for quotes from One Piece...

📚 Found 10 quote(s) from One Piece:

1. 💬 "I'm gonna be the Pirate King!"
👤 Monkey D. Luffy from One Piece

2. 💬 "A man's dream will never die!"
👤 Marshall D. Teach from One Piece
```

## 🛠️ Technical Details

- **Language**: Go 1.19+
- **API**: [Animechan API](https://animechan.vercel.app/)
- **Storage**: JSON file (`favorites.json`)
- **Dependencies**: None (uses only Go standard library)

## 🎨 Features in Detail

### Smart Duplicate Prevention
The app prevents saving duplicate quotes by checking the quote text, character, and anime.

### Error Handling
- Network timeouts (10 seconds)
- API error responses
- File system errors
- Invalid user input

### Beautiful Output
- Emoji-rich interface
- Clean formatting
- Color-coded messages
- Progress indicators

## 🔮 Future Enhancements

Potential features for future versions:
- Quote categories (emotion-based)
- Export favorites to different formats
- Quote sharing functionality
- Batch quote downloading
- Custom API endpoints

## 🤝 Contributing

Feel free to fork this project and submit pull requests for improvements!

## 📄 License

This project is open source and available under the MIT License.

---

**Happy quote hunting! 🎌✨**
