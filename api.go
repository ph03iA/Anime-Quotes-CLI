package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	baseURL = "https://api.animechan.io/v1"
)

// fetchRandomQuote fetches a random anime quote from the API
func fetchRandomQuote() (*Quote, error) {
	// Add a small delay to avoid rate limiting
	time.Sleep(500 * time.Millisecond)
	
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	resp, err := client.Get(baseURL + "/quotes/random")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch random quote: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == 429 {
			return nil, fmt.Errorf("API rate limit exceeded. Please wait a moment and try again")
		}
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	
	return &apiResp.Data, nil
}

// fetchRandomQuoteByAnime fetches a random quote from a specific anime
func fetchRandomQuoteByAnime(anime string) (*Quote, error) {
	// Add a small delay to avoid rate limiting
	time.Sleep(500 * time.Millisecond)
	
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	// URL encode the anime name
	encodedAnime := url.QueryEscape(anime)
	url := fmt.Sprintf("%s/quotes/random?anime=%s", baseURL, encodedAnime)
	
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch random quote by anime: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == 429 {
			return nil, fmt.Errorf("API rate limit exceeded. Please wait a moment and try again")
		}
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	
	return &apiResp.Data, nil
}

// fetchRandomQuoteByCharacter fetches a random quote from a specific character
func fetchRandomQuoteByCharacter(character string) (*Quote, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	// URL encode the character name
	encodedCharacter := url.QueryEscape(character)
	url := fmt.Sprintf("%s/quotes/random?character=%s", baseURL, encodedCharacter)
	
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch random quote by character: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	
	return &apiResp.Data, nil
}

// fetchQuotesByAnime fetches quotes from a specific anime
func fetchQuotesByAnime(anime string) ([]Quote, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	// URL encode the anime name
	encodedAnime := url.QueryEscape(anime)
	url := fmt.Sprintf("%s/quotes?anime=%s", baseURL, encodedAnime)
	
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch quotes by anime: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	var quotes []Quote
	if err := json.Unmarshal(body, &quotes); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	
	return quotes, nil
}

// fetchQuotesByCharacter fetches quotes from a specific character
func fetchQuotesByCharacter(character string) ([]Quote, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	// URL encode the character name
	encodedCharacter := url.QueryEscape(character)
	url := fmt.Sprintf("%s/quotes?character=%s", baseURL, encodedCharacter)
	
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch quotes by character: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	var quotes []Quote
	if err := json.Unmarshal(body, &quotes); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	
	return quotes, nil
}