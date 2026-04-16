package client

import "context"

type ListEntitiesRequest struct {
	Query         string   `json:"query,omitempty"`
	EntityType    string   `json:"entityType,omitempty"` // PEOPLE | TEAMS | CUSTOM_ENTITIES
	PageSize      int      `json:"pageSize,omitempty"`
	Cursor        string   `json:"cursor,omitempty"`
	IncludeFields []string `json:"includeFields,omitempty"`
}

type ListEntitiesResponse struct {
	Results        []EntityResult `json:"results,omitempty"`
	Cursor         string         `json:"cursor,omitempty"`
	HasMoreResults bool           `json:"hasMoreResults,omitempty"`
	TotalCount     int            `json:"totalCount,omitempty"`
}

// EntityResult covers PEOPLE results. Email and title come from the metadata
// envelope on people, which the server flattens onto the top-level Person
// struct on this endpoint. We accept either layout.
type EntityResult struct {
	Name         string          `json:"name,omitempty"`
	ObfuscatedID string          `json:"obfuscatedId,omitempty"`
	Email        string          `json:"email,omitempty"`
	Metadata     *PersonMetadata `json:"metadata,omitempty"`
}

type PersonMetadata struct {
	Email      string `json:"email,omitempty"`
	Title      string `json:"title,omitempty"`
	Department string `json:"department,omitempty"`
	Location   string `json:"location,omitempty"`
	Manager    *struct {
		Name  string `json:"name,omitempty"`
		Email string `json:"email,omitempty"`
	} `json:"manager,omitempty"`
}

func (c *Client) ListEntities(ctx context.Context, req ListEntitiesRequest) (*ListEntitiesResponse, error) {
	var out ListEntitiesResponse
	if err := c.post(ctx, "listentities", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
