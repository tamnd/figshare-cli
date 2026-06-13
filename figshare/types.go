package figshare

import "strings"

// Article is the record emitted for search and top results.
type Article struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	DOI           string `json:"doi"`
	URL           string `json:"url"`
	PublishedDate string `json:"published_date"`
	Type          string `json:"type"`
	Authors       string `json:"authors"`
	Tags          string `json:"tags"`
	Thumb         string `json:"thumb"`
}

// ArticleDetail is the record emitted for the article command.
type ArticleDetail struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	DOI           string `json:"doi"`
	URL           string `json:"url"`
	PublishedDate string `json:"published_date"`
	Type          string `json:"type"`
	Authors       string `json:"authors"`
	Tags          string `json:"tags"`
	Description   string `json:"description"`
	Citation      string `json:"citation"`
	License       string `json:"license"`
	Categories    string `json:"categories"`
	Files         string `json:"files"`
	FileCount     int    `json:"file_count"`
}

// Category is the record emitted for the categories command.
type Category struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	ParentID int    `json:"parent_id"`
}

// ─── wire types ──────────────────────────────────────────────────────────────

type wireArticle struct {
	ID              int64        `json:"id"`
	Title           string       `json:"title"`
	DOI             string       `json:"doi"`
	Handle          string       `json:"handle"`
	URL             string       `json:"url_public_html"`
	PublishedDate   string       `json:"published_date"`
	Thumb           string       `json:"thumb"`
	DefinedTypeName string       `json:"defined_type_name"`
	Authors         []wireAuthor `json:"authors"`
	Tags            []string     `json:"tags"`
}

type wireAuthor struct {
	FullName string `json:"full_name"`
}

type wireArticleDetail struct {
	wireArticle
	Description string         `json:"description"`
	Citation    string         `json:"citation"`
	License     wireLicense    `json:"license"`
	Categories  []wireCategory `json:"categories"`
	Files       []wireFile     `json:"files"`
}

type wireLicense struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type wireFile struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	DownloadURL string `json:"download_url"`
}

type wireCategory struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	ParentID int    `json:"parent_id"`
}

// ─── converters ──────────────────────────────────────────────────────────────

func wireToArticle(w wireArticle) Article {
	authors := make([]string, len(w.Authors))
	for i, a := range w.Authors {
		authors[i] = a.FullName
	}
	return Article{
		ID:            w.ID,
		Title:         w.Title,
		DOI:           w.DOI,
		URL:           w.URL,
		PublishedDate: w.PublishedDate,
		Type:          w.DefinedTypeName,
		Authors:       strings.Join(authors, "; "),
		Tags:          strings.Join(w.Tags, ", "),
		Thumb:         w.Thumb,
	}
}

func wireToArticleDetail(w wireArticleDetail) ArticleDetail {
	a := wireToArticle(w.wireArticle)

	cats := make([]string, len(w.Categories))
	for i, c := range w.Categories {
		cats[i] = c.Title
	}

	files := make([]string, len(w.Files))
	for i, f := range w.Files {
		files[i] = f.Name
	}

	return ArticleDetail{
		ID:            a.ID,
		Title:         a.Title,
		DOI:           a.DOI,
		URL:           a.URL,
		PublishedDate: a.PublishedDate,
		Type:          a.Type,
		Authors:       a.Authors,
		Tags:          a.Tags,
		Description:   stripTags(w.Description),
		Citation:      w.Citation,
		License:       w.License.Name,
		Categories:    strings.Join(cats, "; "),
		Files:         strings.Join(files, "; "),
		FileCount:     len(w.Files),
	}
}

func wireToCategory(w wireCategory) Category {
	return Category(w)
}

// stripTags removes HTML tags from s without using net/html.
func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	out := b.String()
	out = strings.ReplaceAll(out, "&amp;", "&")
	out = strings.ReplaceAll(out, "&lt;", "<")
	out = strings.ReplaceAll(out, "&gt;", ">")
	out = strings.ReplaceAll(out, "&quot;", `"`)
	out = strings.ReplaceAll(out, "&#39;", "'")
	out = strings.ReplaceAll(out, "&apos;", "'")
	out = strings.TrimSpace(out)
	return out
}
