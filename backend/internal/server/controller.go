package server

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type ResponseController struct {
	writer     http.ResponseWriter
	controller *http.ResponseController
}

func NewResponseController(w http.ResponseWriter) (*ResponseController, error) {
	rc := &ResponseController{
		writer:     w,
		controller: http.NewResponseController(w),
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")

	w.WriteHeader(http.StatusOK)

	if err := rc.controller.Flush(); err != nil {
		return nil, err
	}

	return rc, nil
}

func (rc *ResponseController) Send(event string, data any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal SSE event: %w", err)
	}

	if _, err := fmt.Fprintf(
		rc.writer,
		"event: %s\ndata: %s\n\n",
		event,
		payload,
	); err != nil {
		return fmt.Errorf("write SSE event: %w", err)
	}

	if err := rc.controller.Flush(); err != nil {
		return fmt.Errorf("flush SSE event: %w", err)
	}

	return nil
}
