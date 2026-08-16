package pages

import (
	"errors"
	"fmt"
	"os"
)

var contentByPage map[string]string

// LoadPages
// Loads pages on startup
func LoadPages() error {
	pageFiles := map[string]string{
		"about": "pages/about.md",
	}

	loaded := make(map[string]string, len(pageFiles))

	for name, path := range pageFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s page: %w", name, err)
		}

		loaded[name] = string(data)
	}

	contentByPage = loaded
	return nil

}

// GetAboutContent
// Gets a page content based on page name
func GetAboutContent(pageName string) (string, error) {
	pageContent, ok := contentByPage[pageName]
	if !ok {
		return "", errors.New("page not found")
	}
	return pageContent, nil
}
