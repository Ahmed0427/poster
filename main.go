package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const URL = "http://www.omdbapi.com/"

type Movie struct {
	Title    string `json:"Title"`
	Year     string `json:"Year"`
	Poster   string `json:"Poster"`
	Response string `json:"Response"`
	Error    string `json:"Error"`
}

func extractImageExtension(contentType string) (string, error) {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return "", fmt.Errorf("parsing Content-Type: %w", err)
	}

	exts := map[string]string{
		"image/jpeg":    ".jpg",
		"image/png":     ".png",
		"image/gif":     ".gif",
		"image/webp":    ".webp",
		"image/svg+xml": ".svg",
		"image/bmp":     ".bmp",
		"image/tiff":    ".tiff",
		"image/x-icon":  ".ico",
	}

	ext, ok := exts[mediaType]
	if !ok {
		return "", fmt.Errorf("unsupported or unknown image type: %s", mediaType)
	}

	return ext, nil
}

func reqURL(apiKey, title, year string) string {
	t := url.QueryEscape(title)
	y := url.QueryEscape(year)
	return fmt.Sprintf("%s?apikey=%s&t=%s&y=%s", URL, apiKey, t, y)
}

func getPoster(posterURL string) ([]byte, string, error) {
	resp, err := http.Get(posterURL)
	if err != nil {
		return nil, "", fmt.Errorf("fetching poster: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "",
			fmt.Errorf("poster request failed with status %d", resp.StatusCode)
	}

	ext, err := extractImageExtension(resp.Header.Get("Content-Type"))
	if err != nil {
		return nil, "", err
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("reading poster: %w", err)
	}

	return data, ext, nil
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		log.Fatal("API_KEY is required but not set in .env")
	}

	title := flag.String("title", "", "Movie title")
	year := flag.String("year", "", "Release year (YYYY)")
	flag.Parse()

	if *title == "" || *year == "" {
		log.Fatal("Error: both --title and --year must be provided")
	}

	y, err := strconv.Atoi(*year)
	if err != nil || y < 1000 {
		log.Fatal("Error: year must be a valid 4-digit number")
	}

	resp, err := http.Get(reqURL(apiKey, *title, *year))
	if err != nil {
		log.Fatalf("Error fetching movie info: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("OMDb API request failed with status %d", resp.StatusCode)
	}

	movie := Movie{}
	if err := json.NewDecoder(resp.Body).Decode(&movie); err != nil {
		log.Fatalf("Error decoding JSON: %v", err)
	}

	if movie.Response == "False" {
		log.Fatalf("OMDb API error: %s", movie.Error)
	}

	data, ext, err := getPoster(movie.Poster)
	if err != nil {
		log.Fatal(err)
	}

	imgName := strings.Join(strings.Split(*title, " "), "-")
	err = os.WriteFile(fmt.Sprintf("%s%s", imgName, ext), data, 0644)
	if err != nil {
		log.Fatalf("Error saving poster: %v", err)
	}

	fmt.Printf("Poster saved as %s%s\n", imgName, ext)
}
