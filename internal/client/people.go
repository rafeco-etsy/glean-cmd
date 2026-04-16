package client

import "context"

type PeopleRequest struct {
	ObfuscatedIDs  []string `json:"obfuscatedIds,omitempty"`
	EmailIDs       []string `json:"emailIds,omitempty"`
	IncludeFields  []string `json:"includeFields,omitempty"`
	TimezoneOffset int      `json:"timezoneOffset,omitempty"`
}

type PeopleResponse struct {
	Results []PersonResult `json:"results"`
	Errors  []string       `json:"errors,omitempty"`
}

type PersonResult struct {
	Name         string         `json:"name"`
	ObfuscatedID string         `json:"obfuscatedId"`
	Email        string         `json:"email,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

func (c *Client) People(ctx context.Context, req PeopleRequest) (*PeopleResponse, error) {
	var out PeopleResponse
	if err := c.post(ctx, "people", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
