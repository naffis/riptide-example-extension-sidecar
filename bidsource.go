package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/durationpb"

	extv1 "github.com/naffis/riptide-example-extension-sidecar/gen/riptide/ext/v1"
)

const methodGetBids = "GetBids"

// BidRequest is the JSON payload inside InvokeRequest for GetBids.
type BidRequest struct {
	RequestID   string `json:"request_id"`
	TenantID    string `json:"tenant_id"`
	Media       string `json:"media"`
	MinDuration int32  `json:"min_duration_sec"`
	MaxDuration int32  `json:"max_duration_sec"`
	FloorCPM    string `json:"floor_cpm"`
	GeoCountry  string `json:"geo_country"`
}

type BidResult struct {
	ID               string `json:"id"`
	CPM              string `json:"cpm"`
	Currency         string `json:"currency"`
	AdvertiserDomain string `json:"advertiser_domain"`
	AdMarkup         string `json:"ad_markup"`
	DurationSec      int32  `json:"duration_sec"`
}

type BidResponse struct {
	Bids []BidResult `json:"bids"`
}

// BidSourceServer implements ExtensionService for EXTENSION_KIND_BID_SOURCE.
type BidSourceServer struct {
	extv1.UnimplementedExtensionServiceServer
	Name          string
	Entitlement   string
	LatencyBudget time.Duration
}

func (s *BidSourceServer) Describe(context.Context, *extv1.DescribeRequest) (*extv1.DescribeResponse, error) {
	name := s.Name
	if name == "" {
		name = "sample-bid-source"
	}
	var budget *durationpb.Duration
	if s.LatencyBudget > 0 {
		budget = durationpb.New(s.LatencyBudget)
	}
	return &extv1.DescribeResponse{Descriptor_: &extv1.Descriptor{
		Name: name, Version: "1.0.0", Kind: extv1.ExtensionKind_EXTENSION_KIND_BID_SOURCE,
		Entitlement: s.Entitlement, LatencyBudget: budget,
	}}, nil
}

func (s *BidSourceServer) Health(context.Context, *extv1.HealthRequest) (*extv1.HealthResponse, error) {
	return &extv1.HealthResponse{Ok: true, Detail: "ok"}, nil
}

func (s *BidSourceServer) Invoke(ctx context.Context, req *extv1.InvokeRequest) (*extv1.InvokeResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetMethod() != methodGetBids {
		return &extv1.InvokeResponse{Errors: []string{"unsupported method: " + req.GetMethod()}}, nil
	}
	var in BidRequest
	if err := json.Unmarshal(req.GetPayload(), &in); err != nil {
		return &extv1.InvokeResponse{Errors: []string{"malformed payload: " + err.Error()}}, nil
	}
	out, err := json.Marshal(BidResponse{Bids: GenerateBids(in)})
	if err != nil {
		return &extv1.InvokeResponse{Errors: []string{err.Error()}}, nil
	}
	return &extv1.InvokeResponse{Result: out}, nil
}

// GenerateBids bids floor + 1.0000 CPM on video/audio with a positive max duration; otherwise no bid.
func GenerateBids(in BidRequest) []BidResult {
	if in.Media != "video" && in.Media != "audio" {
		return nil
	}
	if in.MaxDuration <= 0 {
		return nil
	}
	floor := decimal.Zero
	if in.FloorCPM != "" {
		d, err := decimal.NewFromString(in.FloorCPM)
		if err != nil {
			return nil
		}
		floor = d
	}
	cpm := floor.Add(decimal.NewFromInt(1)).StringFixed(4)
	return []BidResult{{
		ID:               "sample-external:" + in.RequestID,
		CPM:              cpm,
		Currency:         "USD",
		AdvertiserDomain: "sample-external-demand.example",
		AdMarkup:         "https://sample-external-demand.example/vast?id=" + in.RequestID,
		DurationSec:      in.MaxDuration,
	}}
}
