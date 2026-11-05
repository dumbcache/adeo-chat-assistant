package db

import (
	"context"
	"net/http"
)

type CatalogAction struct {
	Label  string `json:"label"`
	Prompt string `json:"prompt"`
}

type ActionCatalog map[string][]CatalogAction

func (c *Client) GetActionCatalog(
	ctx context.Context,
) (ActionCatalog, error) {
	var catalog ActionCatalog

	err := c.do(
		ctx,
		http.MethodGet,
		"action-catalog",
		nil,
		nil,
		&catalog,
	)
	if err != nil {
		return nil, err
	}

	return catalog, nil
}

func (c *Client) SaveActionCatalog(
	ctx context.Context,
	catalog ActionCatalog,
) error {
	return c.do(
		ctx,
		http.MethodPut,
		"action-catalog",
		nil,
		catalog,
		nil,
	)
}
