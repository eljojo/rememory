package core

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func testShare() *Share {
	return NewShare(2, 1, 5, 3, "Alice", []byte("example shamir share payload"))
}

func TestParseShareRoundTrip(t *testing.T) {
	share := testShare()

	parsed, err := ParseShare([]byte(share.Encode()))
	if err != nil {
		t.Fatalf("ParseShare: %v", err)
	}

	if parsed.Version != share.Version || parsed.Index != share.Index ||
		parsed.Total != share.Total || parsed.Threshold != share.Threshold {
		t.Errorf("metadata mismatch: got v%d i%d n%d k%d, want v%d i%d n%d k%d",
			parsed.Version, parsed.Index, parsed.Total, parsed.Threshold,
			share.Version, share.Index, share.Total, share.Threshold)
	}
	if parsed.Holder != share.Holder {
		t.Errorf("holder: got %q, want %q", parsed.Holder, share.Holder)
	}
	if !bytes.Equal(parsed.Data, share.Data) {
		t.Errorf("data: got %q, want %q", parsed.Data, share.Data)
	}
	if parsed.Checksum != share.Checksum {
		t.Errorf("checksum: got %q, want %q", parsed.Checksum, share.Checksum)
	}
	// Encode() writes v2 timestamps with minute precision.
	if !parsed.Created.Equal(share.Created.Truncate(time.Minute)) {
		t.Errorf("created: got %v, want %v", parsed.Created, share.Created)
	}
}

// ParseShare's documented use case is a full README.txt file containing the
// PEM block among other text.
func TestParseShareEmbeddedInReadme(t *testing.T) {
	share := testShare()
	readme := "REMENBER - keep this file safe.\n\nYour share:\n\n" +
		share.Encode() +
		"\nThank you for being a key holder.\n"

	parsed, err := ParseShare([]byte(readme))
	if err != nil {
		t.Fatalf("ParseShare: %v", err)
	}
	if parsed.Holder != share.Holder || !bytes.Equal(parsed.Data, share.Data) {
		t.Errorf("parsed share mismatch: holder %q, data %q", parsed.Holder, parsed.Data)
	}
}

func TestParseShareRejectsCorruptData(t *testing.T) {
	share := testShare()
	share.Data = append([]byte(nil), share.Data...)
	share.Data[0] ^= 0xff // flip one bit; Checksum header stays stale

	parsed, err := ParseShare([]byte(share.Encode()))
	if err == nil || !strings.Contains(err.Error(), "share checksum verification failed") {
		t.Fatalf("expected checksum verification error, got parsed=%v err=%v", parsed, err)
	}
	if parsed != nil {
		t.Errorf("expected no Share on checksum failure, got %v", parsed)
	}
}

func TestParseShareRequiresChecksum(t *testing.T) {
	share := testShare()

	var sb strings.Builder
	for _, line := range strings.Split(share.Encode(), "\n") {
		if strings.HasPrefix(line, "Checksum: ") {
			continue
		}
		sb.WriteString(line)
		sb.WriteString("\n")
	}

	parsed, err := ParseShare([]byte(sb.String()))
	if err == nil || !strings.Contains(err.Error(), "share missing checksum") {
		t.Fatalf("expected missing-checksum error, got parsed=%v err=%v", parsed, err)
	}
	if parsed != nil {
		t.Errorf("expected no Share on missing checksum, got %v", parsed)
	}
}

func TestParseShareRejectsTamperedChecksum(t *testing.T) {
	share := testShare()
	pem := strings.Replace(share.Encode(),
		"Checksum: "+share.Checksum,
		"Checksum: sha256:"+strings.Repeat("0", 64), 1)

	parsed, err := ParseShare([]byte(pem))
	if err == nil || !strings.Contains(err.Error(), "share checksum verification failed") {
		t.Fatalf("expected checksum verification error, got parsed=%v err=%v", parsed, err)
	}
	if parsed != nil {
		t.Errorf("expected no Share on checksum mismatch, got %v", parsed)
	}
}
