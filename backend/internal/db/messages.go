package db

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

type Message struct {
	ID             string          `json:"id"`
	ConversationID string          `json:"conversationId,omitempty"`
	SequenceNo     int             `json:"sequenceNo,omitempty"`
	Role           string          `json:"role"`
	Content        *string         `json:"content"`
	ToolCalls      json.RawMessage `json:"toolCalls,omitempty"`
	ToolCallID     *string         `json:"toolCallId"`
	CreatedAt      string          `json:"createdAt,omitempty"`
}

type CreateMessageRequest struct {
	ID         string          `json:"id"`
	Role       string          `json:"role"`
	Content    *string         `json:"content"`
	ToolCalls  json.RawMessage `json:"toolCalls,omitempty"`
	ToolCallID *string         `json:"toolCallId,omitempty"`
}

func (c *Client) CreateMessage(
	ctx context.Context,
	conversationID string,
	userID string,
	input CreateMessageRequest,
) (*Message, error) {
	query := url.Values{}
	query.Set("userId", userID)

	endpoint := "conversations/" +
		pathSegment(conversationID) +
		"/messages"

	var message Message

	err := c.do(
		ctx,
		http.MethodPost,
		endpoint,
		query,
		input,
		&message,
	)
	if err != nil {
		return nil, err
	}

	return &message, nil
}

func (c *Client) GetMessages(
	ctx context.Context,
	conversationID string,
	userID string,
	turns *int,
) ([]Message, error) {
	query := url.Values{}
	query.Set("userId", userID)

	if turns != nil {
		query.Set("turns", strconv.Itoa(*turns))
	}

	endpoint := "conversations/" +
		pathSegment(conversationID) +
		"/messages"

	var messages []Message

	err := c.do(
		ctx,
		http.MethodGet,
		endpoint,
		query,
		nil,
		&messages,
	)
	if err != nil {
		return nil, err
	}

	return messages, nil
}
