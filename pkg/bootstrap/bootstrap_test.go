package bootstrap

import (
	"slices"
	"testing"
)

func TestBuildInstallPlanWindowsAndDarwin(t *testing.T) {
	winSteps, err := BuildInstallPlan("windows", "both", true)
	if err != nil {
		t.Fatalf("windows plan: %v", err)
	}
	if len(winSteps) != 4 {
		t.Fatalf("expected 4 windows steps, got %d", len(winSteps))
	}
	for _, s := range winSteps {
		if s.Bin != "winget" || !slices.Contains(s.Args, "--silent") {
			t.Fatalf("expected structured winget silent args, got %+v", s)
		}
	}

	macHost, err := BuildInstallPlan("darwin", "host", false)
	if err != nil {
		t.Fatalf("darwin host plan: %v", err)
	}
	if len(macHost) != 2 {
		t.Fatalf("expected 2 darwin host steps (rustdesk+sunshine), got %+v", macHost)
	}
}

func TestInspectReturnsAllFourComponents(t *testing.T) {
	rep := Inspect(InspectOptions{
		RustDeskPath:  "/nonexistent/rustdesk",
		SunshinePath:  "/nonexistent/sunshine",
		MoonlightPath: "/nonexistent/moonlight",
	})
	if len(rep.Components) != 4 {
		t.Fatalf("expected 4 components, got %d", len(rep.Components))
	}
	if rep.AllReady {
		t.Fatalf("expected AllReady=false when binaries missing")
	}
}
