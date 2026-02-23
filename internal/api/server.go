package api

import (
	"context"
	"net/http"

	"tesla-1/internal/campaign"
	"tesla-1/internal/config"
	"tesla-1/internal/kafka"
	"tesla-1/internal/observability"
)

type CampaignService interface {
	CreateCampaign(ctx context.Context, c campaign.Campaign) error
	GetCampaign(ctx context.Context, campaignID string) (campaign.Campaign, error)
	UpdateCampaignStatus(ctx context.Context, campaignID string, status campaign.CampaignStatus) (campaign.Campaign, error)
	ListCampaignDevices(ctx context.Context, campaignID, status string) ([]campaign.DeviceCampaignState, error)
	DeviceHistory(ctx context.Context, deviceID string) ([]campaign.DeviceEvent, error)
}

type Dependencies struct {
	Config    config.Config
	Service   *campaign.Service
	Publisher kafka.Publisher
	Consumer  *kafka.StatusConsumer
	Metrics   *observability.Metrics
}

type Server struct {
	deps Dependencies
}

func NewServer(deps Dependencies) *Server {
	return &Server{deps: deps}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /campaigns", s.createCampaign)
	mux.HandleFunc("GET /campaigns/", s.getCampaign)
	mux.HandleFunc("POST /campaigns/", s.campaignActions)
	mux.HandleFunc("GET /devices/", s.getDeviceHistory)
	mux.Handle("/metrics", s.deps.Metrics.Handler())
	mux.HandleFunc("GET /healthz", s.healthz)
	return mux
}
