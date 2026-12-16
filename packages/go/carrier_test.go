package oway

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// TestListCarrierOffers verifies the convenience wrapper unwraps the
// generated client's response correctly + propagates the API key /
// auth headers as the shipper-side wrappers do.
func TestListCarrierOffers(t *testing.T) {
	c, srv := newTestServer(t, okToken,
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/carrier/offers" {
				t.Errorf("unexpected path %q", r.URL.Path)
			}
			if got := r.Header.Get("x-oway-api-key"); got != "oway_sk_test" {
				t.Errorf("api key header = %q, want oway_sk_test", got)
			}
			writeJSON(w, http.StatusOK, `[{"id":"off-1"},{"id":"off-2"}]`)
		})
	defer srv.Close()

	offers, err := c.ListCarrierOffers(context.Background())
	if err != nil {
		t.Fatalf("ListCarrierOffers: %v", err)
	}
	if len(offers) != 2 {
		t.Errorf("len(offers) = %d, want 2", len(offers))
	}
}

func TestAcceptCarrierOffer_RequiresIdentifier(t *testing.T) {
	c, srv := newTestServer(t, okToken,
		func(http.ResponseWriter, *http.Request) {
			t.Fatal("API should not be called when identifier missing")
		})
	defer srv.Close()

	_, err := c.AcceptCarrierOffer(context.Background(), "", AcceptOfferRequest{})
	if err == nil {
		t.Fatal("expected error for empty identifier, got nil")
	}
}

func TestSubmitCarrierTrips_RequiresAtLeastOne(t *testing.T) {
	c, srv := newTestServer(t, okToken,
		func(http.ResponseWriter, *http.Request) {
			t.Fatal("API should not be called for empty trip slice")
		})
	defer srv.Close()

	if err := c.SubmitCarrierTrips(context.Background(), nil); err == nil {
		t.Error("expected error for nil trips, got nil")
	}
	if err := c.SubmitCarrierTrips(context.Background(), []CarrierTripRequest{}); err == nil {
		t.Error("expected error for empty trips, got nil")
	}
}

// TestGetCarrierShipment_UsesCarrierEndpoint guards against an easy
// mistake — calling the shipper-side GetShipmentWithResponse from the
// carrier wrapper. The generated client suffixes the carrier-side
// method "1"; this test verifies the wrapper hits /v1/carrier/shipments/{id}.
func TestGetCarrierShipment_UsesCarrierEndpoint(t *testing.T) {
	var hitPath string
	c, srv := newTestServer(t, okToken,
		func(w http.ResponseWriter, r *http.Request) {
			hitPath = r.URL.Path
			writeJSON(w, http.StatusOK, `{"id":"ship-1"}`)
		})
	defer srv.Close()

	_, err := c.GetCarrierShipment(context.Background(), "ship-1")
	if err != nil {
		t.Fatalf("GetCarrierShipment: %v", err)
	}
	if hitPath != "/v1/carrier/shipments/ship-1" {
		t.Errorf("hit path = %q, want /v1/carrier/shipments/ship-1", hitPath)
	}
}

func TestGetCarrierTracking(t *testing.T) {
	c, srv := newTestServer(t, okToken,
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/carrier/shipments/off-1/tracking" {
				t.Errorf("unexpected path %q", r.URL.Path)
			}
			writeJSON(w, http.StatusOK, `{"order_number":"ZKYQ5"}`)
		})
	defer srv.Close()

	trk, err := c.GetCarrierTracking(context.Background(), "off-1")
	if err != nil {
		t.Fatalf("GetCarrierTracking: %v", err)
	}
	if trk == nil || trk.OrderNumber == nil || *trk.OrderNumber != "ZKYQ5" {
		t.Errorf("unexpected tracking %+v", trk)
	}
}

func TestGetCarrierTracking_RequiresIdentifier(t *testing.T) {
	c, srv := newTestServer(t, okToken,
		func(http.ResponseWriter, *http.Request) {
			t.Fatal("API should not be called when identifier missing")
		})
	defer srv.Close()

	if _, err := c.GetCarrierTracking(context.Background(), ""); err == nil {
		t.Fatal("expected error for empty identifier, got nil")
	}
}

func TestCarrierDocumentCompletion(t *testing.T) {
	c, srv := newTestServer(t, okToken, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-oway-api-key") != "carrier-key" {
			t.Error("company identity was not propagated")
		}
		if r.Header.Get("Authorization") == "" {
			t.Error("bearer token missing")
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /v1/carrier/shipments/offer-1/upload":
			writeJSON(w, http.StatusOK, `{"document_id":"document-1","upload_url":"https://example.com/upload","content_type":"application/pdf"}`)
		case "PUT /v1/carrier/shipments/offer-1/uploads/document-1/confirm":
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["document_type"] != "PROOF_OF_DELIVERY" || body["file_name"] != "pod.pdf" || body["content_type"] != "application/pdf" {
				t.Errorf("incorrect metadata: %v", body)
			}
			writeJSON(w, http.StatusOK, `{"document_id":"document-1","review_status":"PENDING"}`)
		case "GET /v1/carrier/shipments/offer-1/documents/document-1":
			writeJSON(w, http.StatusOK, `{"document_id":"document-1","review_status":"APPROVED","download_url":"https://example.com/pod.pdf"}`)
		default:
			t.Errorf("unexpected operation %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	})
	defer srv.Close()
	ctx := WithCompanyAPIKey(context.Background(), "carrier-key")
	staging, err := c.RequestCarrierUploadURL(ctx, "offer-1", UploadUrlRequest{DocumentType: "PROOF_OF_DELIVERY", ContentType: "application/pdf"})
	if err != nil || staging == nil || staging.DocumentId == nil || *staging.DocumentId != "document-1" {
		t.Fatalf("upload URL: %+v %v", staging, err)
	}
	completed, err := c.ConfirmCarrierUpload(ctx, "offer-1", *staging.DocumentId, UploadConfirmationRequest{DocumentType: "PROOF_OF_DELIVERY", ContentType: "application/pdf", FileName: "pod.pdf"})
	if err != nil || completed == nil || completed.ReviewStatus == nil || *completed.ReviewStatus != "PENDING" {
		t.Fatalf("completion: %+v %v", completed, err)
	}
	doc, err := c.GetCarrierUploadedDocument(ctx, "offer-1", *staging.DocumentId)
	if err != nil || doc == nil || doc.DownloadUrl == nil || *doc.DownloadUrl != "https://example.com/pod.pdf" {
		t.Fatalf("retrieval: %+v %v", doc, err)
	}
}

func TestCarrierDocumentErrors(t *testing.T) {
	c, srv := newTestServer(t, okToken, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusConflict, `{"reason":"upload_missing","detail":"Upload bytes before completion"}`)
	})
	defer srv.Close()
	if _, err := c.ConfirmCarrierUpload(context.Background(), "offer-1", "document-1", UploadConfirmationRequest{}); err == nil {
		t.Fatal("completion conflict must propagate")
	}
	if _, err := c.ConfirmCarrierUpload(context.Background(), "offer-1", "", UploadConfirmationRequest{}); err == nil {
		t.Fatal("empty document ID must fail")
	}
	if _, err := c.GetCarrierUploadedDocument(context.Background(), "", "document-1"); err == nil {
		t.Fatal("empty shipment ID must fail")
	}
}

func TestReportExceptionWithoutIdempotencyKey(t *testing.T) {
	c, srv := newTestServer(t, okToken, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Idempotency-Key"); got != "" {
			t.Errorf("unexpected idempotency key %q", got)
		}
		writeJSON(w, http.StatusOK, `{"exception_recorded":true}`)
	})
	defer srv.Close()
	result, err := c.ReportException(context.Background(), "offer-1", ExceptionReportRequest{})
	if err != nil || result == nil || result.ExceptionRecorded == nil || !*result.ExceptionRecorded {
		t.Fatalf("ReportException = %+v, %v", result, err)
	}
}

func TestReportExceptionWithIdempotencyKey(t *testing.T) {
	c, srv := newTestServer(t, okToken, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/carrier/shipments/offer-1/exception" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if got := r.Header.Get("Idempotency-Key"); got != "exception-job-1" {
			t.Errorf("idempotency key = %q", got)
		}
		writeJSON(w, http.StatusOK, `{"exception_recorded":true}`)
	})
	defer srv.Close()

	result, err := c.ReportExceptionWithIdempotencyKey(context.Background(), "offer-1", "exception-job-1", ExceptionReportRequest{})
	if err != nil || result == nil || result.ExceptionRecorded == nil || !*result.ExceptionRecorded {
		t.Fatalf("ReportExceptionWithIdempotencyKey = %+v, %v", result, err)
	}
}

func TestReportExceptionWithIdempotencyKey_RequiresKey(t *testing.T) {
	c, srv := newTestServer(t, okToken, func(http.ResponseWriter, *http.Request) {
		t.Fatal("API should not be called without a key")
	})
	defer srv.Close()
	if _, err := c.ReportExceptionWithIdempotencyKey(context.Background(), "offer-1", "", ExceptionReportRequest{}); err == nil {
		t.Fatal("expected an empty key error")
	}
}

func TestReportMilestone(t *testing.T) {
	occurredAt := time.Date(2026, 7, 1, 8, 30, 0, 0, time.UTC)
	c, srv := newTestServer(t, okToken, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/carrier/shipments/offer-1/milestones" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["type"] != "ARRIVED_AT_PICKUP" || body["occurred_at"] != "2026-07-01T08:30:00Z" {
			t.Errorf("incorrect milestone body: %v", body)
		}
		coordinates, ok := body["coordinates"].(map[string]any)
		if !ok || coordinates["latitude"] != 33.7701 || coordinates["longitude"] != -118.1937 {
			t.Errorf("incorrect coordinates: %v", body["coordinates"])
		}
		writeJSON(w, http.StatusOK, `{"type":"ARRIVED_AT_PICKUP","source":"CARRIER_API","occurredAt":"2026-07-01T08:30:00Z","lat":33.7701,"lng":-118.1937}`)
	})
	defer srv.Close()

	lat, lng := 33.7701, -118.1937
	result, err := c.ReportMilestone(context.Background(), "offer-1", MilestoneReportRequest{
		Type: MilestoneArrivedAtPickup, OccurredAt: occurredAt,
		Coordinates: &EventCoordinates{Latitude: &lat, Longitude: &lng},
	})
	if err != nil {
		t.Fatalf("ReportMilestone: %v", err)
	}
	if result == nil || result.Type == nil || *result.Type != "ARRIVED_AT_PICKUP" || result.Source == nil || *result.Source != "CARRIER_API" || result.OccurredAt == nil || !result.OccurredAt.Equal(occurredAt) {
		t.Fatalf("unexpected milestone response: %+v", result)
	}
}

func TestReportMilestone_RequiresIdentifier(t *testing.T) {
	c, srv := newTestServer(t, okToken, func(http.ResponseWriter, *http.Request) {
		t.Fatal("API should not be called when identifier missing")
	})
	defer srv.Close()

	if _, err := c.ReportMilestone(context.Background(), "", MilestoneReportRequest{}); err == nil {
		t.Fatal("expected an empty identifier error")
	}
}

func TestReportMilestone_ReturnsTypedError(t *testing.T) {
	c, srv := newTestServer(t, okToken, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusConflict, `{"reason":"invalid_state","detail":"Shipment is delivered"}`)
	})
	defer srv.Close()

	_, err := c.ReportMilestone(context.Background(), "offer-1", MilestoneReportRequest{})
	apiErr, ok := AsError(err)
	if !ok || apiErr.StatusCode != http.StatusConflict || apiErr.Code != "invalid_state" {
		t.Fatalf("error = %v, want typed 409 invalid_state", err)
	}
}
