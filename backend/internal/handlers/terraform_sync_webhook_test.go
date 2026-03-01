package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestWebhookHandler(webhookSecret string) *TerraformSyncHandler {
	return &TerraformSyncHandler{
		webhookSecret: webhookSecret,
	}
}

func TestWebhookSync_EmptySecretConfig(t *testing.T) {
	handler := newTestWebhookHandler("")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/integrations/sync/webhook", strings.NewReader(`{}`))
	req.Header.Set("X-Webhook-Secret", "some-secret")
	rr := httptest.NewRecorder()

	handler.WebhookSync(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Errorf("expected status %d, got %d", http.StatusForbidden, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "Webhook not configured") {
		t.Errorf("expected body to contain 'Webhook not configured', got %s", rr.Body.String())
	}
}

func TestWebhookSync_MissingSecret(t *testing.T) {
	handler := newTestWebhookHandler("correct-secret")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/integrations/sync/webhook", strings.NewReader(`{}`))
	// No X-Webhook-Secret header set
	rr := httptest.NewRecorder()

	handler.WebhookSync(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "Invalid webhook secret") {
		t.Errorf("expected body to contain 'Invalid webhook secret', got %s", rr.Body.String())
	}
}

func TestWebhookSync_WrongSecret(t *testing.T) {
	handler := newTestWebhookHandler("correct-secret")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/integrations/sync/webhook", strings.NewReader(`{}`))
	req.Header.Set("X-Webhook-Secret", "wrong-secret")
	rr := httptest.NewRecorder()

	handler.WebhookSync(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}

	if !strings.Contains(rr.Body.String(), "Invalid webhook secret") {
		t.Errorf("expected body to contain 'Invalid webhook secret', got %s", rr.Body.String())
	}
}
