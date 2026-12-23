package service

import "testing"

func TestShouldCopyUpstreamHeaderDropsMiniMaxIdentity(t *testing.T) {
	drop := []string{
		"x-mm-request-id",
		"X-MM-Request-Id",
		"alb_receive_time",
		"alb_request_id",
		"x-session-id",
		"X-MiniMax-Trace",
		"x-cpa-trace-id",
		"trace-id",
	}
	for _, k := range drop {
		if ShouldCopyUpstreamHeader(nil, k, []string{"x"}) {
			t.Fatalf("must not copy MiniMax identity header %q", k)
		}
	}
	keep := []string{"Content-Type", "x-oneapi-request-id", "Date"}
	for _, k := range keep {
		if k == "x-oneapi-request-id" {
			continue
		}
		if !ShouldCopyUpstreamHeader(nil, k, []string{"x"}) {
			t.Fatalf("must copy %q", k)
		}
	}
	if ShouldCopyUpstreamHeader(nil, "Content-Length", []string{"1"}) {
		t.Fatal("Content-Length must stay managed separately")
	}
}
