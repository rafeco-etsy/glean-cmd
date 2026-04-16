package client

import "context"

// DocumentSpec identifies a document to fetch — by URL or by Glean id.
type DocumentSpec struct {
	URL string `json:"url,omitempty"`
	ID  string `json:"id,omitempty"`
}

type GetDocumentsRequest struct {
	DocumentSpecs []DocumentSpec `json:"documentSpecs"`
	IncludeFields []string       `json:"includeFields,omitempty"`
}

// DocumentOrError is one entry in the response map: either a Document or a
// non-empty Error string.
type DocumentOrError struct {
	Document *Document `json:",inline,omitempty"`
	Error    string    `json:"error,omitempty"`
	// We keep the raw fields too in case the server returns the document
	// inline rather than nested.
	ID         string            `json:"id,omitempty"`
	Title      string            `json:"title,omitempty"`
	URL        string            `json:"url,omitempty"`
	Datasource string            `json:"datasource,omitempty"`
	DocType    string            `json:"docType,omitempty"`
	Content    *DocumentContent  `json:"content,omitempty"`
	Metadata   *DocumentMetadata `json:"metadata,omitempty"`
}

// DocumentContent holds the body of a document when DOCUMENT_CONTENT was requested.
type DocumentContent struct {
	FullTextList []string `json:"fullTextList,omitempty"`
	FullText     string   `json:"fullText,omitempty"`
}

type GetDocumentsResponse struct {
	Documents map[string]DocumentOrError `json:"documents"`
}

func (c *Client) GetDocuments(ctx context.Context, req GetDocumentsRequest) (*GetDocumentsResponse, error) {
	var out GetDocumentsResponse
	if err := c.post(ctx, "getdocuments", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
