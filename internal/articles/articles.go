package articles

import (
	"errors"
	"fmt"
	"github.com/goccy/go-yaml"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Article struct {
	Slug        string    `yaml:"slug"`
	Title       string    `yaml:"title"`
	Summary     string    `yaml:"summary"`
	Content     string    `yaml:"-"`
	Tags        []string  `yaml:"tags"`
	PublishedAt time.Time `yaml:"publishedAt"`
	Author      string    `yaml:"author"`
}

type ArticleSummary struct {
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	PublishedAt time.Time `json:"publishedAt"`
	Author      string    `json:"author"`
}

var articlesBySlug map[string]Article

// LoadArticles
// Loads articles into memory on startup
func LoadArticles() error {
	entries, err := os.ReadDir("articles")
	if err != nil {
		return fmt.Errorf("read articles directory: %w", err)
	}

	loaded := make(map[string]Article)

	for _, entry := range entries {
		if entry.IsDir() ||
			!strings.EqualFold(filepath.Ext(entry.Name()), ".md") {
			continue
		}

		path := filepath.Join("articles", entry.Name())

		fileContent, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read article %q: %w", path, err)
		}

		article, err := parseArticle(fileContent)
		if err != nil {
			return fmt.Errorf("parse article %q: %w", path, err)
		}

		if _, exists := loaded[article.Slug]; exists {
			return fmt.Errorf(
				"duplicate article slug %q",
				article.Slug,
			)
		}

		loaded[article.Slug] = article
	}

	articlesBySlug = loaded
	return nil

}

func parseArticle(data []byte) (Article, error) {
	const delimiter = "---"

	parts := strings.SplitN(string(data), delimiter, 3)
	if len(parts) != 3 {
		return Article{}, errors.New("missing or invalid front matter")
	}

	var article Article
	if err := yaml.Unmarshal([]byte(parts[1]), &article); err != nil {
		return Article{}, fmt.Errorf("parse front matter: %w", err)
	}

	article.Content = strings.TrimSpace(parts[2])

	if article.Slug == "" {
		return Article{}, errors.New("article slug is required")
	}

	return article, nil
}

// GetArticles
// Gets the list of articles page
func GetArticles() []ArticleSummary {
	articleSummaries := make([]ArticleSummary, 0, len(articlesBySlug))

	for _, article := range articlesBySlug {
		articleSummaries = append(articleSummaries, ArticleSummary{
			Slug:        article.Slug,
			Title:       article.Title,
			Summary:     article.Summary,
			PublishedAt: article.PublishedAt,
			Author:      article.Author,
		})
	}

	sort.Slice(articleSummaries, func(i, j int) bool {
		return articleSummaries[i].PublishedAt.After(articleSummaries[j].PublishedAt)
	})

	return articleSummaries

}

// GetRecentArticles
// Gets up to limit articles, newest first.
func GetRecentArticles(limit int) []ArticleSummary {
	if limit <= 0 {
		return []ArticleSummary{}
	}

	articleSummaries := GetArticles()
	if len(articleSummaries) > limit {
		articleSummaries = articleSummaries[:limit]
	}

	return articleSummaries
}

// GetArticle
// Gets an article when requested
func GetArticle(slug string) (Article, error) {
	a, found := articlesBySlug[slug]
	if !found {
		return Article{}, errors.New("article not found")
	}

	return a, nil
}
