package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type NewsAPIResponse struct {
	Status  string `json:"status"`
	Results []struct {
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Link        string   `json:"link"`
		PubDate     string   `json:"pubDate"`
		SourceID    string   `json:"source_id"`
		Country     []string `json:"country"`
		Category    []string `json:"category"`
		ImageURL    string   `json:"image_url"`
	} `json:"results"`
}

type Article struct {
	Title       string
	Description string
	Link        string
	PubDate     string
	Category    string
	SourceID    string
	ImageURL    string
}

type PageData struct {
	Title      string
	Date       string
	Trending   []Article
	Latest     []Article
	Technology []Article
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	news, err := fetchNews()
	if err != nil {
		log.Printf("Error fetching news: %v", err)
		data := PageData{
			Title:      "NextPage - Modern News Portal",
			Date:       time.Now().Format("Monday, January 2, 2006"),
			Trending:   []Article{},
			Latest:     []Article{},
			Technology: []Article{},
		}
		renderTemplate(w, data)
		return
	}

	data := PageData{
		Title:      "NextPage - Modern News Portal",
		Date:       time.Now().Format("Monday, January 2, 2006"),
		Trending:   getTrendingNews(news),
		Latest:     getLatestNews(news),
		Technology: getTechNews(news),
	}

	renderTemplate(w, data)
}
func renderTemplate(w http.ResponseWriter, data PageData) {

	log.Printf("=== DEBUG TEMPLATE DATA ===")
	log.Printf("Title: %s", data.Title)
	log.Printf("Date: %s", data.Date)
	log.Printf("Trending articles: %d", len(data.Trending))
	for i, article := range data.Trending {
		log.Printf("Trending[%d]: Title=%s, ImageURL='%s'", i, article.Title, article.ImageURL)
	}

	tmpl, err := template.ParseFiles("desain/news.html")
	if err != nil {
		log.Printf("ERROR parsing template: %v", err)
		http.Error(w, "Template not found: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		log.Printf("ERROR executing template: %v", err)
		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
	} else {
		log.Printf(" Template rendered successfully")
	}
}

// func renderTemplate(w http.ResponseWriter, data PageData) {
// 	tmpl, err := template.ParseFiles("desain/news.html")
// 	if err != nil {
// 		http.Error(w, "Template not found: "+err.Error(), http.StatusInternalServerError)
// 		return
// 	}

// 	err = tmpl.Execute(w, data)
// 	if err != nil {
// 		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
// 	}
// }

func GetNews(w http.ResponseWriter, r *http.Request) {
	news, err := fetchNews()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(news)
}

func fetchNews() (NewsAPIResponse, error) {
	apiKey := os.Getenv("NEWSDATA_API_KEY")
	if apiKey == "" {
		return NewsAPIResponse{}, fmt.Errorf("API key not found")
	}

	url := fmt.Sprintf("https://newsdata.io/api/1/news?apikey=%s&category=technology,science&language=en", apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return NewsAPIResponse{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return NewsAPIResponse{}, err
	}

	var newsResp NewsAPIResponse
	if err := json.Unmarshal(body, &newsResp); err != nil {
		return NewsAPIResponse{}, err
	}

	return newsResp, nil
}
func SearchNewsHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Please provide a search query using ?q=keyword", http.StatusBadRequest)
		return
	}

	news, err := fetchNewsByQuery(query)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error fetching news: %v", err), http.StatusInternalServerError)
		return
	}

	data := PageData{
		Title:      fmt.Sprintf("Search results for '%s' - NextPage", query),
		Date:       time.Now().Format("Monday, January 2, 2006"),
		Trending:   getTrendingNews(news),
		Latest:     getLatestNews(news),
		Technology: getTechNews(news),
	}

	renderTemplate(w, data)
}
func fetchNewsByQuery(query string) (NewsAPIResponse, error) {
	apiKey := os.Getenv("NEWSDATA_API_KEY")
	if apiKey == "" {
		return NewsAPIResponse{}, fmt.Errorf("API key not found")
	}

	encodedQuery := url.QueryEscape(query)
	apiURL := fmt.Sprintf(
		"https://newsdata.io/api/1/news?apikey=%s&q=%s&language=id&category=entertainment",
		apiKey, encodedQuery,
	)

	resp, err := http.Get(apiURL)
	if err != nil {
		return NewsAPIResponse{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return NewsAPIResponse{}, err
	}

	var newsResp NewsAPIResponse
	if err := json.Unmarshal(body, &newsResp); err != nil {
		return NewsAPIResponse{}, err
	}

	return newsResp, nil
}

func getTrendingNews(news NewsAPIResponse) []Article {
	var trending []Article
	for i, result := range news.Results {
		if i >= 4 {
			break
		}
		category := "Technology"
		if len(result.Category) > 0 {
			category = result.Category[0]
		}
		trending = append(trending, Article{
			Title:       result.Title,
			Description: truncateDescription(result.Description, 100),
			Link:        result.Link,
			PubDate:     formatDate(result.PubDate),
			Category:    category,
			SourceID:    result.SourceID,
			ImageURL:    getSafeImageURL(result.ImageURL),
		})
	}
	return trending
}
func isValidImageURL(url string) bool {
	if url == "" {
		return false
	}
	if strings.Contains(url, "{{") || strings.Contains(url, "}}") {
		return false
	}
	if !strings.HasPrefix(url, "http") {
		return false
	}
	return true
}

func getLatestNews(news NewsAPIResponse) []Article {
	var latest []Article
	for i := 4; i < 8 && i < len(news.Results); i++ {
		result := news.Results[i]
		category := "Technology"
		if len(result.Category) > 0 {
			category = result.Category[0]
		}
		latest = append(latest, Article{
			Title:       result.Title,
			Description: truncateDescription(result.Description, 80),
			Link:        result.Link,
			PubDate:     formatDate(result.PubDate),
			Category:    category,
			SourceID:    result.SourceID,
			ImageURL:    getSafeImageURL(result.ImageURL),
		})
	}
	return latest
}

func getTechNews(news NewsAPIResponse) []Article {
	var tech []Article
	for i := 8; i < 12 && i < len(news.Results); i++ {
		result := news.Results[i]
		tech = append(tech, Article{
			Title:       result.Title,
			Description: truncateDescription(result.Description, 60),
			Link:        result.Link,
			PubDate:     formatDate(result.PubDate),
			Category:    "Tech",
			SourceID:    result.SourceID,
			ImageURL:    getSafeImageURL(result.ImageURL),
		})
	}
	return tech
}

func truncateDescription(desc string, length int) string {
	if len(desc) <= length {
		return desc
	}
	return desc[:length] + "..."
}

func getSafeImageURL(imageURL string) string {
	if isValidImageURL(imageURL) {
		return imageURL
	}
	return ""
}

func formatDate(dateStr string) string {
	if dateStr == "" {
		return time.Now().Format("Jan 02, 2006")
	}
	t, err := time.Parse(time.RFC3339, dateStr)
	if err != nil {
		return time.Now().Format("Jan 02, 2006")
	}
	return t.Format("Jan 02, 2006")
}

func CreateNews(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("POST: Create a new news entry (simulated)\n"))
}

func UpdateNews(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("PUT: Update an existing news entry (simulated)\n"))
}

func DeleteNews(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("DELETE: Delete a news entry (simulated)\n"))
}

func main() {
	os.Setenv("NEWSDATA_API_KEY", "pub_d72c7df2de5f4454afc899f03514b11c")

	// os.MkdirAll("desain", 0755)
	// os.MkdirAll("assets", 0755)

	http.HandleFunc("/", HomeHandler)
	http.HandleFunc("/api/news", GetNews)
	http.HandleFunc("/news/create", CreateNews)
	http.HandleFunc("/news/update", UpdateNews)
	http.HandleFunc("/news/delete", DeleteNews)

	http.HandleFunc("/search", SearchNewsHandler)
	// http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("assets"))))
	http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))

	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
