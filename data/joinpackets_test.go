package data

import (
	"slices"
	"testing"

	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
)

// TestCameraPackets checks that the camera packets decode, that the free camera is among the
// presets and that a preset only builds on one there is.
func TestCameraPackets(t *testing.T) {
	presets, err := CameraPresets()
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, p := range presets.Presets {
		names[p.Name] = true
	}
	if !names["minecraft:free"] {
		t.Errorf("no free camera in %v", names)
	}
	for _, p := range presets.Presets {
		if p.Parent != "" && !names[p.Parent] {
			t.Errorf("%s builds on %s, which there is not", p.Name, p.Parent)
		}
	}
	if _, err := CameraAimAssistPresets(); err != nil {
		t.Error(err)
	}
	if _, err := CameraSplines(); err != nil {
		t.Error(err)
	}
}

// TestCameraTakesScheme checks that the cameras with control schemes of their own are cameras there are.
func TestCameraTakesScheme(t *testing.T) {
	presets, err := CameraPresets()
	if err != nil {
		t.Fatal(err)
	}
	for name := range cameraSchemes {
		if !slices.ContainsFunc(presets.Presets, func(p protocol.CameraPreset) bool { return p.Name == name }) {
			t.Errorf("no camera %s", name)
		}
	}
	if CameraTakesScheme("", packet.ControlSchemeCameraRelative) || !CameraTakesScheme("", packet.ControlSchemeLockedPlayerRelativeStrafe) {
		t.Error("a player's own view takes the locked scheme only")
	}
}
