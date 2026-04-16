package client

import "context"

type SearchRequest struct {
	Query          string                `json:"query"`
	PageSize       int                   `json:"pageSize,omitempty"`
	Cursor         string                `json:"cursor,omitempty"`
	TrackingToken  string                `json:"trackingToken,omitempty"`
	RequestOptions *SearchRequestOptions `json:"requestOptions,omitempty"`
}

type SearchRequestOptions struct {
	DatasourcesFilter           []string `json:"datasourcesFilter,omitempty"`
	FacetBucketSize             int      `json:"facetBucketSize,omitempty"`
	ResponseHints               []string `json:"responseHints,omitempty"`
	ReturnLLMContentOverSnippets bool    `json:"returnLlmContentOverSnippets,omitempty"`
}

type SearchResponse struct {
	Results        []SearchResult `json:"results"`
	TrackingToken  string         `json:"trackingToken,omitempty"`
	Cursor         string         `json:"cursor,omitempty"`
	HasMoreResults bool           `json:"hasMoreResults,omitempty"`
	RequestID      string         `json:"requestID,omitempty"`
}

type SearchResult struct {
	Title       string    `json:"title,omitempty"`
	URL         string    `json:"url"`
	NativeAppURL string   `json:"nativeAppUrl,omitempty"`
	Snippets    []Snippet `json:"snippets,omitempty"`
	Document    *Document `json:"document,omitempty"`
}

type Snippet struct {
	Text     string `json:"text,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
	URL      string `json:"url,omitempty"`
}

type Document struct {
	ID         string            `json:"id,omitempty"`
	Title      string            `json:"title,omitempty"`
	URL        string            `json:"url,omitempty"`
	Datasource string            `json:"datasource,omitempty"`
	DocType    string            `json:"docType,omitempty"`
	Metadata   *DocumentMetadata `json:"metadata,omitempty"`
}

type DocumentMetadata struct {
	DocumentID string  `json:"documentId,omitempty"`
	ObjectType string  `json:"objectType,omitempty"`
	MimeType   string  `json:"mimeType,omitempty"`
	Container  string  `json:"container,omitempty"`
	CreateTime string  `json:"createTime,omitempty"`
	UpdateTime string  `json:"updateTime,omitempty"`
	Author     *Person `json:"author,omitempty"`
}

type Person struct {
	Name         string `json:"name,omitempty"`
	ObfuscatedID string `json:"obfuscatedId,omitempty"`
	Email        string `json:"email,omitempty"`
}

func (c *Client) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	var out SearchResponse
	if err := c.post(ctx, "search", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
