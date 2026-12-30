package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

// testSeed 是测试专用私钥，与生产公钥无关。
var testSeed = func() []byte {
	b := make([]byte, ed25519.SeedSize)
	for i := range b {
		b[i] = byte(i + 1)
	}
	return b
}()

func testPub() ed25519.PublicKey {
	return ed25519.NewKeyFromSeed(testSeed).Public().(ed25519.PublicKey)
}

func testSign(t *testing.T, p Payload) string {
	t.Helper()
	code, err := Sign(p, ed25519.NewKeyFromSeed(testSeed))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return code
}

func TestSignVerify(t *testing.T) {
	p := Payload{
		Version:   1,
		HWID:      "ETR1-AAAAAA-BBBBBB-CCCCCC-DDDDDD-EE",
		Name:      "测试机",
		IssuedAt:  time.Now().UTC().Format(time.RFC3339),
		Network:   &NetworkConfig{NetworkName: "net", NetworkSecret: "secret"},
		TailRemote: &TailRemoteConfig{DirectPort: 7444},
	}
	code := testSign(t, p)
	got, err := ParseWithKey(code, time.Now(), p.HWID, testPub())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.Name != p.Name || got.Network == nil || got.Network.NetworkName != "net" {
		t.Fatalf("unexpected payload: %+v", got)
	}
	if !strings.HasPrefix(code, Prefix) {
		t.Fatalf("missing prefix")
	}
}

func TestParseRejectsWrongHWID(t *testing.T) {
	p := Payload{Version: 1, HWID: "ETR1-AAAAAA-BBBBBB-CCCCCC-DDDDDD-EE", IssuedAt: time.Now().UTC().Format(time.RFC3339)}
	code := testSign(t, p)
	if _, err := ParseWithKey(code, time.Now(), "ETR1-OTHER", testPub()); err == nil {
		t.Fatal("expected hardware mismatch error")
	}
}

func TestParseRejectsTampered(t *testing.T) {
	p := Payload{Version: 1, HWID: "ETR1-AAAAAA-BBBBBB-CCCCCC-DDDDDD-EE", IssuedAt: time.Now().UTC().Format(time.RFC3339)}
	code := testSign(t, p)
	parts := strings.Split(code, ".")
	if len(parts) != 3 {
		t.Fatalf("bad format")
	}
	parts[1] = base64.RawURLEncoding.EncodeToString([]byte(`{"v":1,"hwid":"ETR1-AAAAAA-BBBBBB-CCCCCC-DDDDDD-EE"}`))
	if _, err := ParseWithKey(strings.Join(parts, "."), time.Now(), p.HWID, testPub()); err == nil {
		t.Fatal("expected signature error")
	}
}

func TestParseRejectsExpired(t *testing.T) {
	p := Payload{
		Version:   1,
		HWID:      "ETR1-AAAAAA-BBBBBB-CCCCCC-DDDDDD-EE",
		IssuedAt:  time.Now().Add(-48 * time.Hour).UTC().Format(time.RFC3339),
		ExpiresAt: time.Now().Add(-1 * time.Hour).UTC().Format(time.RFC3339),
	}
	code := testSign(t, p)
	if _, err := ParseWithKey(code, time.Now(), p.HWID, testPub()); err == nil {
		t.Fatal("expected expiry error")
	}
}

func TestNormalize(t *testing.T) {
	if got := Normalize("  ETL1.abc \n def "); got != "ETL1.abcdef" {
		t.Fatalf("unexpected normalize: %q", got)
	}
}
