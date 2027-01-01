package discovery

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"
)

// spinningReaders counts dnssd socket readers still in their read loop. One
// parked on a channel send is not counted: it uses no CPU.
func spinningReaders() int {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	n := 0
	for g := range strings.SplitSeq(string(buf), "\n\n") {
		header, _, _ := strings.Cut(g, "\n")
		if strings.Contains(g, "dnssd.(*mdnsConn).readInto") && !strings.Contains(header, "[chan send") {
			n++
		}
	}
	return n
}

// A finished browse must not leave dnssd's readers retrying a closed socket.
func TestBrowseOnceStopsReaders(t *testing.T) {
	r := New(Self{Name: "me", Fingerprint: "0123456789abcdef", HTTPPort: 29005}, 0)
	before := spinningReaders()
	for range 3 {
		err := r.browseOnce(context.Background(), 100*time.Millisecond)
		if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			t.Skipf("no mDNS socket here: %v", err)
		}
	}
	deadline := time.Now().Add(3 * time.Second)
	for spinningReaders() > before {
		if time.Now().After(deadline) {
			t.Fatalf("%d dnssd readers still running after browsing ended", spinningReaders()-before)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
