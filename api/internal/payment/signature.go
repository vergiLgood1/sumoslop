package payment

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const signatureTolerance = 5 * time.Minute

// ErrBadSignature reports a missing, malformed, stale or mismatched signature.
var ErrBadSignature = errors.New("invalid signature")

// Signature signs and verifies webhook bodies with HMAC-SHA256.
type Signature struct {
	Secret string
}

// Sign returns a header of the form "t=<unix>,v1=<hex>".
func (s Signature) Sign(body []byte, ts time.Time) string {
	mac := hmac.New(sha256.New, []byte(s.Secret))
	fmt.Fprintf(mac, "%d.", ts.Unix())
	mac.Write(body)
	return "t=" + strconv.FormatInt(ts.Unix(), 10) + ",v1=" + hex.EncodeToString(mac.Sum(nil))
}

// Verify checks the timestamp window and the HMAC in constant time.
func (s Signature) Verify(header string, body []byte, now time.Time) error {
	var rawTS, rawSig string
	for _, part := range strings.Split(header, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch key {
		case "t":
			rawTS = value
		case "v1":
			rawSig = value
		}
	}
	if rawTS == "" || rawSig == "" {
		return ErrBadSignature
	}

	ts, err := strconv.ParseInt(rawTS, 10, 64)
	if err != nil {
		return ErrBadSignature
	}
	skew := now.Sub(time.Unix(ts, 0))
	if skew < -signatureTolerance || skew > signatureTolerance {
		return ErrBadSignature
	}

	got, err := hex.DecodeString(rawSig)
	if err != nil {
		return ErrBadSignature
	}
	mac := hmac.New(sha256.New, []byte(s.Secret))
	fmt.Fprintf(mac, "%d.", ts)
	mac.Write(body)
	if !hmac.Equal(got, mac.Sum(nil)) {
		return ErrBadSignature
	}
	return nil
}
