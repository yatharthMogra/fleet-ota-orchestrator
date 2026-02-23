package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"tesla-1/internal/campaign"
)

type createCampaignRequest struct {
	ID             string                  `json:"id"`
	Name           string                  `json:"name"`
	DesiredVersion string                  `json:"desiredVersion"`
	Targeting      campaign.Targeting      `json:"targeting"`
	WavePolicy     campaign.WavePolicy     `json:"wavePolicy"`
	RollbackPolicy campaign.RollbackPolicy `json:"rollbackPolicy"`
}

func (s *Server) createCampaign(w http.ResponseWriter, r *http.Request) {
	if !hasIdempotencyKey(r) {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}
	var req createCampaignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	c := campaign.Campaign{
		ID:             req.ID,
		Name:           req.Name,
		DesiredVersion: req.DesiredVersion,
		Targeting:      req.Targeting,
		WavePolicy:     req.WavePolicy,
		RollbackPolicy: req.RollbackPolicy,
	}
	if err := s.deps.Service.CreateCampaign(r.Context(), c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": req.ID, "status": "created"})
}

func (s *Server) getCampaign(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/campaigns/")
	if strings.HasSuffix(path, "/devices") {
		s.getCampaignDevices(w, r, strings.TrimSuffix(path, "/devices"))
		return
	}
	c, err := s.deps.Service.GetCampaign(r.Context(), path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) campaignActions(w http.ResponseWriter, r *http.Request) {
	if !hasIdempotencyKey(r) {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/campaigns/")
	parts := strings.Split(path, "/")
	if len(parts) == 3 && parts[1] == "devices" && r.Method == http.MethodGet {
		s.getCampaignDevices(w, r, parts[0])
		return
	}
	if len(parts) < 2 {
		http.Error(w, "campaign action missing", http.StatusBadRequest)
		return
	}

	statusMap := map[string]campaign.CampaignStatus{
		"start":    campaign.CampaignRunning,
		"pause":    campaign.CampaignPaused,
		"resume":   campaign.CampaignRunning,
		"abort":    campaign.CampaignAborted,
		"rollback": campaign.CampaignPaused,
	}
	status, ok := statusMap[parts[1]]
	if !ok {
		http.Error(w, "unsupported action", http.StatusBadRequest)
		return
	}

	c, err := s.deps.Service.UpdateCampaignStatus(context.Background(), parts[0], status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) getCampaignDevices(w http.ResponseWriter, r *http.Request, campaignID string) {
	status := r.URL.Query().Get("status")
	devices, err := s.deps.Service.ListCampaignDevices(r.Context(), campaignID, status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, devices)
}

func (s *Server) getDeviceHistory(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/devices/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[1] != "update-history" {
		http.Error(w, "unknown endpoint", http.StatusNotFound)
		return
	}

	events, err := s.deps.Service.DeviceHistory(r.Context(), parts[0])
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now().UTC(),
		"signals":   s.deps.Metrics.Healthy(),
	})
}

func hasIdempotencyKey(r *http.Request) bool {
	value := r.Header.Get("Idempotency-Key")
	return strings.TrimSpace(value) != ""
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil && !errors.Is(err, http.ErrHandlerTimeout) {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}
