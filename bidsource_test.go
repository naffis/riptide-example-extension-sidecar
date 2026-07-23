package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	extv1 "github.com/naffis/riptide-example-extension-sidecar/gen/riptide/ext/v1"
)

func TestGenerateBids_video(t *testing.T) {
	bids := GenerateBids(BidRequest{
		RequestID: "r1", Media: "video", MaxDuration: 30, FloorCPM: "1.5000",
	})
	if len(bids) != 1 {
		t.Fatalf("len=%d", len(bids))
	}
	if bids[0].CPM != "2.5000" {
		t.Fatalf("cpm=%s", bids[0].CPM)
	}
}

func TestGenerateBids_bannerNoBid(t *testing.T) {
	if got := GenerateBids(BidRequest{Media: "banner", MaxDuration: 30, FloorCPM: "1.0000"}); len(got) != 0 {
		t.Fatalf("expected no bid, got %+v", got)
	}
}

func TestInvoke_getBids(t *testing.T) {
	s := &BidSourceServer{Name: "t", LatencyBudget: 40 * time.Millisecond}
	payload, _ := json.Marshal(BidRequest{
		RequestID: "r2", Media: "audio", MaxDuration: 15, FloorCPM: "0.5000",
	})
	resp, err := s.Invoke(context.Background(), &extv1.InvokeRequest{Method: methodGetBids, Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Errors) != 0 {
		t.Fatalf("errors=%v", resp.Errors)
	}
	var out BidResponse
	if err := json.Unmarshal(resp.Result, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Bids) != 1 || out.Bids[0].CPM != "1.5000" {
		t.Fatalf("out=%+v", out)
	}
}

func TestInvoke_honorsCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &BidSourceServer{}
	_, err := s.Invoke(ctx, &extv1.InvokeRequest{Method: methodGetBids, Payload: []byte(`{}`)})
	if err == nil {
		t.Fatal("expected cancel error")
	}
}

func TestDescribe(t *testing.T) {
	s := &BidSourceServer{Name: "demo", LatencyBudget: 50 * time.Millisecond}
	out, err := s.Describe(context.Background(), &extv1.DescribeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if out.GetDescriptor_().GetKind() != extv1.ExtensionKind_EXTENSION_KIND_BID_SOURCE {
		t.Fatalf("kind=%v", out.GetDescriptor_().GetKind())
	}
}
