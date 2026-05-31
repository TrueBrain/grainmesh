package webserver

import (
	"encoding/json"
	"net/http"

	"github.com/TrueBrain/grainmesh/examples/demo/messages"
)

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	s.logger.Info("ingress received request", "url", r.URL.String())

	response, err := s.system.Ask(r.Context(), "DemoApp", "ingress-id", &messages.HelloRequest{
		Text: "Hello from ingress!",
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error())) //nolint:errcheck
		return
	}

	responseJSON, err := json.Marshal(response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error())) //nolint:errcheck
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(responseJSON) //nolint:errcheck
}
