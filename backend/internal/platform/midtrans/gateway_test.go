package midtrans

import (
	"crypto/sha512"
	"encoding/hex"
	"testing"

	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
)

func TestVerifySignature(t *testing.T) {
	gateway := New(config.MidtransConfig{
		ServerKey: "SB-Mid-server-test",
		ClientKey: "SB-Mid-client-test",
	})

	orderID := "ORDER-1"
	statusCode := "200"
	grossAmount := "150000"
	payload := orderID + statusCode + grossAmount + "SB-Mid-server-test"
	sum := sha512.Sum512([]byte(payload))
	validSignature := hex.EncodeToString(sum[:])

	if !gateway.VerifySignature(orderID, statusCode, grossAmount, validSignature) {
		t.Fatal("expected valid Midtrans signature to pass")
	}
	if gateway.VerifySignature(orderID, statusCode, grossAmount, "tampered") {
		t.Fatal("expected invalid signature to fail")
	}
}
