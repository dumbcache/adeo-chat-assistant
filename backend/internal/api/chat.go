package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/dumbcache/adeo-chat-assistant/internal/mcpclient"
)

type chatRequest struct {
	Message string `json:"message"`
}

type chatResponse struct {
	Reply string `json:"reply"`
}

func handleChat(w http.ResponseWriter, r *http.Request, router *mcpclient.Router) {
	reqBody := chatRequest{}

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		writeJSON(w, http.StatusBadRequest, chatResponse{
			Reply: "please check the request",
		})
		return
	}

	if strings.TrimSpace(reqBody.Message) == "" {
		writeJSON(w, http.StatusBadRequest, chatResponse{
			Reply: "message should not be empty",
		})
		return
	}

	writeJSON(w, http.StatusOK, chatResponse{
		Reply: reqBody.Message,
	})
}
