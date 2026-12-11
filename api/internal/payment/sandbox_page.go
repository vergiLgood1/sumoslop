package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// TopupLookup resolves a top-up by provider reference for the sandbox page.
type TopupLookup interface {
	TopupByProviderRef(ctx context.Context, providerRef string) (Topup, error)
}

// SandboxPage serves the local payment page and delivers the signed webhook.
type SandboxPage struct {
	lookup     TopupLookup
	sig        Signature
	target     string
	provider   *Sandbox
	httpClient *http.Client
	now        func() time.Time
}

// NewSandboxPage builds the sandbox page handler set.
func NewSandboxPage(lookup TopupLookup, provider *Sandbox, sig Signature, webhookTarget string) *SandboxPage {
	return &SandboxPage{
		lookup: lookup, sig: sig, target: webhookTarget, provider: provider,
		httpClient: &http.Client{Timeout: 5 * time.Second},
		now:        time.Now,
	}
}

var payTemplate = template.Must(template.New("pay").Parse(`<!doctype html>
<html lang="id">
<head><meta charset="utf-8"><title>Sandbox Pembayaran</title></head>
<body>
  <main>
    <h1>Sandbox Pembayaran</h1>
    <p>Referensi: <code>{{.Ref}}</code></p>
    <p>Nominal: Rp{{.Amount}}</p>
    <p>Status: {{.Status}}</p>
    {{if .CanPay}}<form method="post" action="/sandbox/pay/{{.Ref}}/complete"><button type="submit">Bayar</button></form>{{end}}
  </main>
</body>
</html>`))

type payView struct {
	Ref    string
	Amount int64
	Status string
	CanPay bool
}

// Pay renders the payment page for a reference.
func (p *SandboxPage) Pay(w http.ResponseWriter, r *http.Request) {
	ref := strings.TrimPrefix(r.URL.Path, "/sandbox/pay/")
	if i := strings.Index(ref, "/"); i >= 0 {
		ref = ref[:i]
	}
	topup, err := p.lookup.TopupByProviderRef(r.Context(), ref)
	if err != nil {
		http.Error(w, "topup tidak ditemukan", http.StatusNotFound)
		return
	}
	p.render(w, payView{Ref: ref, Amount: topup.Amount, Status: topup.Status, CanPay: topup.Status == "pending"})
}

// Complete delivers a signed "paid" webhook and renders the outcome.
func (p *SandboxPage) Complete(w http.ResponseWriter, r *http.Request) {
	ref := strings.TrimPrefix(r.URL.Path, "/sandbox/pay/")
	ref = strings.TrimSuffix(ref, "/complete")
	topup, err := p.lookup.TopupByProviderRef(r.Context(), ref)
	if err != nil {
		http.Error(w, "topup tidak ditemukan", http.StatusNotFound)
		return
	}
	if topup.Status != "pending" {
		p.render(w, payView{Ref: ref, Amount: topup.Amount, Status: topup.Status})
		return
	}

	event := map[string]any{
		"event_id":     "sbx_evt_" + uuid.NewString(),
		"provider_ref": ref,
		"amount":       topup.Amount,
		"status":       "paid",
		"occurred_at":  p.now().UTC().Format(time.RFC3339),
	}
	body, err := json.Marshal(event)
	if err != nil {
		http.Error(w, "gagal menyiapkan event", http.StatusInternalServerError)
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, p.target, bytes.NewReader(body))
	if err != nil {
		http.Error(w, "gagal menghubungi webhook", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Sumoslop-Signature", p.sig.Sign(body, p.now()))

	res, err := p.httpClient.Do(req)
	if err != nil {
		http.Error(w, "gagal menghubungi webhook", http.StatusBadGateway)
		return
	}
	defer res.Body.Close()

	status := "gagal"
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		status = "dibayar"
	}
	p.render(w, payView{Ref: ref, Amount: topup.Amount, Status: status})
}

func (p *SandboxPage) render(w http.ResponseWriter, view payView) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := payTemplate.Execute(w, view); err != nil {
		http.Error(w, fmt.Sprintf("render: %v", err), http.StatusInternalServerError)
	}
}
