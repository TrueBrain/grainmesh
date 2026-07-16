package webserver

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/TrueBrain/grainmesh/internal/message"
	"github.com/TrueBrain/grainmesh/internal/registries"
)

func (s *Server) handleAsk(w http.ResponseWriter, r *http.Request) {
	s.handleReceive(w, r, true)
}

func (s *Server) handleTell(w http.ResponseWriter, r *http.Request) {
	s.handleReceive(w, r, false)
}

func (s *Server) handleReceive(w http.ResponseWriter, r *http.Request, waitForResponse bool) {
	appType := chi.URLParam(r, "appType")
	instanceID := chi.URLParam(r, "instanceID")

	if appType == "" || instanceID == "" {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	if !s.isLocalFn(r.Context(), appType, instanceID) {
		http.Error(w, http.StatusText(http.StatusMisdirectedRequest), http.StatusMisdirectedRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodySize)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	defer r.Body.Close() //nolint:errcheck

	request, err := message.FromJson(body)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	response, err := s.dispatchFn(r.Context(), appType, instanceID, waitForResponse, request)
	if err != nil {
		if errors.Is(err, registries.ErrUnknownApp) {
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
			return
		}
		if errors.Is(err, context.Canceled) {
			http.Error(w, http.StatusText(http.StatusRequestTimeout), http.StatusRequestTimeout)
			return
		}
		type_, _ := message.GetTypeByName(request)
		s.logger.Error(err, "failed to dispatch message", "appType", appType, "instanceID", instanceID, "messageType", type_)

		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	data, err := message.ToJson(response)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data) //nolint:errcheck
}
