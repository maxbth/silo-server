package requests

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Wording limits from the request_router.v1 contract: a step name and a
// label are at most 24 characters, a detail at most 140.
const (
	maxWordingLabel  = 24
	maxWordingDetail = 140
)

// StatusWording is how a router plugin describes one status of a request on
// its step: a short label ("Searching") and an optional sentence ("Radarr
// adds it once it's out, expected December 18, 2026.").
type StatusWording struct {
	Label  string
	Detail string
}

// RouterWording is the wording a router capability declares in its manifest:
// its step's name and what to say while a target is queued (accepted by the
// downstream service, nothing moving yet) or downloading.
type RouterWording struct {
	Step        string
	Queued      StatusWording
	Downloading StatusWording
}

// TargetWording is what a live target shows on the router's step: the
// step's name and the label and detail for where the target is. Every field
// is plugin text, already checked against the contract's limits; an empty
// field means the client uses its own words.
type TargetWording struct {
	Step   string
	Label  string
	Detail string
}

// IsZero reports whether the wording says nothing.
func (w TargetWording) IsZero() bool {
	return w == TargetWording{}
}

// cleanWordingField keeps a plugin's wording field only when it meets the
// contract: one line, no leading or trailing spaces, no control characters,
// and at most limit characters. A field that breaks a rule is dropped, not
// repaired, so a client never shows text the plugin did not write.
func cleanWordingField(s string, limit int) string {
	if s == "" || !utf8.ValidString(s) || strings.TrimSpace(s) != s || utf8.RuneCountInString(s) > limit {
		return ""
	}
	if strings.IndexFunc(s, unicode.IsControl) >= 0 {
		return ""
	}
	return s
}

func cleanStatusWording(w StatusWording) StatusWording {
	return StatusWording{
		Label:  cleanWordingField(w.Label, maxWordingLabel),
		Detail: cleanWordingField(w.Detail, maxWordingDetail),
	}
}

func cleanRouterWording(w RouterWording) RouterWording {
	return RouterWording{
		Step:        cleanWordingField(w.Step, maxWordingLabel),
		Queued:      cleanStatusWording(w.Queued),
		Downloading: cleanStatusWording(w.Downloading),
	}
}

// resolveTargetWording works out what a target in status shows: the
// plugin's answer for the target when it gave one, else the manifest's
// wording for the status. A label in the answer replaces the manifest's label
// and detail; a detail alone replaces only the detail. A target that is not
// queued or downloading shows none.
func resolveTargetWording(manifest RouterWording, status Status, override StatusWording) TargetWording {
	var base StatusWording
	switch status {
	case StatusQueued:
		base = manifest.Queued
	case StatusDownloading:
		base = manifest.Downloading
	default:
		return TargetWording{}
	}
	override = cleanStatusWording(override)
	switch {
	case override.Label != "":
		base = override
	case override.Detail != "":
		base.Detail = override.Detail
	}
	return TargetWording{Step: manifest.Step, Label: base.Label, Detail: base.Detail}
}

// Wording is what the request shows on the router's step, from its live
// targets: the label and detail of the first target, in quality order, whose
// status matches the request's (downloading while any target downloads, else
// queued) and that has a label or detail, and the first step name any live
// target has. It is nil when the request is not queued or downloading, or no
// live target has any wording.
func (r *Request) Wording() *TargetWording {
	if r.Outcome != OutcomeActive || (r.Status != StatusQueued && r.Status != StatusDownloading) {
		return nil
	}
	var out TargetWording
	for _, t := range r.Targets {
		if t.Status != StatusQueued && t.Status != StatusDownloading {
			continue
		}
		if out.Step == "" {
			out.Step = t.Wording.Step
		}
		if out.Label == "" && out.Detail == "" && t.Status == r.Status {
			out.Label, out.Detail = t.Wording.Label, t.Wording.Detail
		}
	}
	if out.IsZero() {
		return nil
	}
	return &out
}
