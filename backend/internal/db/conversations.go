package db

import (
	"context"
	"net/http"
	"net/url"
)

type Conversation struct {
	ID        string `json:"id"`
	UserID    string `json:"userId,omitempty"`
	Title     string `json:"title"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type CreateConversationRequest struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
	Title  string `json:"title"`
}

type UpdateConversationRequest struct {
	Title string `json:"title"`
}

func (c *Client) CreateConversation(
	ctx context.Context,
	input CreateConversationRequest,
) (*Conversation, error) {
	var conversation Conversation

	err := c.do(
		ctx,
		http.MethodPost,
		"conversations",
		nil,
		input,
		&conversation,
	)
	if err != nil {
		return nil, err
	}

	return &conversation, nil
}

func (c *Client) ListConversations(
	ctx context.Context,
	userID string,
) ([]Conversation, error) {
	query := url.Values{}
	query.Set("userId", userID)

	var conversations []Conversation

	err := c.do(
		ctx,
		http.MethodGet,
		"conversations",
		query,
		nil,
		&conversations,
	)
	if err != nil {
		return nil, err
	}

	return conversations, nil
}

func (c *Client) UpdateConversation(
	ctx context.Context,
	conversationID string,
	userID string,
	input UpdateConversationRequest,
) (*Conversation, error) {
	query := url.Values{}
	query.Set("userId", userID)

	endpoint := "conversations/" + pathSegment(conversationID)

	var conversation Conversation

	err := c.do(
		ctx,
		http.MethodPatch,
		endpoint,
		query,
		input,
		&conversation,
	)
	if err != nil {
		return nil, err
	}

	return &conversation, nil
}

func (c *Client) DeleteConversation(
	ctx context.Context,
	conversationID string,
	userID string,
) error {
	query := url.Values{}
	query.Set("userId", userID)

	endpoint := "conversations/" + pathSegment(conversationID)

	return c.do(
		ctx,
		http.MethodDelete,
		endpoint,
		query,
		nil,
		nil,
	)
}
