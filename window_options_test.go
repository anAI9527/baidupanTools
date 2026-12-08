package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestWindowOptionsStartNormalAndNotFullscreen(t *testing.T) {
	options := newWindowOptions()

	if options.StartState != application.WindowStateNormal {
		t.Fatalf("StartState = %v; want normal", options.StartState)
	}
	if options.Width > 1100 || options.Height > 760 {
		t.Fatalf("startup size = %dx%d; want no larger than 1100x760", options.Width, options.Height)
	}
	if options.MinWidth < 720 || options.MinHeight < 520 {
		t.Fatalf("minimum size = %dx%d; too small for the full layout", options.MinWidth, options.MinHeight)
	}
}
