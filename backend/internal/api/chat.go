package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/dumbcache/adeo-chat-assistant/internal/agent"
)

type chatRequest struct {
	Message string `json:"message"`
}

type chatResponse struct {
	Reply string `json:"reply"`
}

func handleChat(w http.ResponseWriter, r *http.Request, a *agent.Agent) {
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

	reply, err := a.Chat(r.Context(), reqBody.Message)
	log.Println(reply, err)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, chatResponse{
			Reply: "failed to process the message",
		})
		return
	}

	writeJSON(w, http.StatusOK, chatResponse{
		Reply: reply,
	})

}
