package requests

import (
	"context"
	"strings"
	"testing"
)

func TestResolveTargetWording(t *testing.T) {
	manifest := RouterWording{
		Step:        "Seerr",
		Queued:      StatusWording{Label: "Searching", Detail: "Seerr takes it from here."},
		Downloading: StatusWording{Label: "Downloading"},
	}
	tests := []struct {
		name     string
		status   Status
		override StatusWording
		want     TargetWording
	}{
		{"manifest words a queued target", StatusQueued, StatusWording{},
			TargetWording{Step: "Seerr", Label: "Searching", Detail: "Seerr takes it from here."}},
		{"a label replaces label and detail", StatusQueued, StatusWording{Label: "Not out yet"},
			TargetWording{Step: "Seerr", Label: "Not out yet"}},
		{"a detail alone replaces only the detail", StatusQueued, StatusWording{Detail: "Expected December 18, 2026."},
			TargetWording{Step: "Seerr", Label: "Searching", Detail: "Expected December 18, 2026."}},
		{"a label over the limit is dropped", StatusQueued, StatusWording{Label: strings.Repeat("x", 25)},
			TargetWording{Step: "Seerr", Label: "Searching", Detail: "Seerr takes it from here."}},
		{"a detail on two lines is dropped", StatusDownloading, StatusWording{Detail: "one\ntwo"},
			TargetWording{Step: "Seerr", Label: "Downloading"}},
		{"a finished target has none", StatusCompleted, StatusWording{Label: "Not out yet"}, TargetWording{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveTargetWording(manifest, tt.status, tt.override); got != tt.want {
				t.Fatalf("wording = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// A status pass stores what the plugin says about a live target, falls back
// to the manifest when the plugin stops wording it, and the request carries
// the wording of the target in its own status.
func TestStatusPassStoresRouterWording(t *testing.T) {
	store := newFakeStore()
	service, router := downloadRefreshService(store)
	router.wording = map[int]RouterWording{1: {Step: "Seerr", Downloading: StatusWording{Label: "Downloading"}}}
	progress := &DownloadProgress{Phase: DownloadPhaseQueued, BytesTotal: 1000, BytesLeft: 1000, Downloads: 1}
	seedDownloadTarget(t, store, "req-1", "router-1", Quality1080p, StatusDownloading, progress)
	router.statuses = []RouterTargetStatus{{
		Quality: Quality1080p, ConnectionID: "router-1", Status: StatusDownloading, Progress: progress,
		Wording: StatusWording{Label: "Not out yet", Detail: "Expected December 18, 2026."},
	}}

	if _, err := service.RefreshDownloads(context.Background(), 200, 0); err != nil {
		t.Fatalf("RefreshDownloads: %v", err)
	}
	want := TargetWording{Step: "Seerr", Label: "Not out yet", Detail: "Expected December 18, 2026."}
	if got := onlyTarget(t, store, "req-1").Wording; got != want {
		t.Fatalf("wording = %+v, want %+v", got, want)
	}
	req, err := service.GetRequest(context.Background(), Viewer{IsAdmin: true}, "req-1")
	if err != nil {
		t.Fatalf("GetRequest: %v", err)
	}
	if got := req.Wording(); got == nil || *got != want {
		t.Fatalf("request wording = %+v, want %+v", got, want)
	}

	router.statuses[0].Wording = StatusWording{}
	if _, err := service.RefreshDownloads(context.Background(), 200, 0); err != nil {
		t.Fatalf("RefreshDownloads: %v", err)
	}
	if got := onlyTarget(t, store, "req-1").Wording; got != (TargetWording{Step: "Seerr", Label: "Downloading"}) {
		t.Fatalf("wording after the plugin stopped wording it = %+v, want the manifest's", got)
	}
}
