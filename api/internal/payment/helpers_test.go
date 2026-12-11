package payment_test

import (
	"net/http"
	"strings"
)

func newJSONRequest(body string) (*http.Request, error) {
	req, err := http.NewRequest("POST", "/api/v1/webhooks/payments", strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}
