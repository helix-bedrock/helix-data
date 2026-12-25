package data

import (
	"slices"

	"github.com/helix-bedrock/protocol/packet"
)

// cameraSchemes are the control schemes each vanilla camera takes besides the one every camera
// takes, as BDS 1.26.70 answers /controlscheme with each of them. The camera packets don't have them.
var cameraSchemes = map[string][]byte{
	"minecraft:fixed_boom":   allSchemes,
	"minecraft:free":         allSchemes,
	"minecraft:follow_orbit": {packet.ControlSchemeCameraRelative, packet.ControlSchemePlayerRelative},
}

// allSchemes are the control schemes only some cameras take.
var allSchemes = []byte{
	packet.ControlSchemeCameraRelative, packet.ControlSchemeCameraRelativeStrafe,
	packet.ControlSchemePlayerRelative, packet.ControlSchemePlayerRelativeStrafe,
}

// CameraTakesScheme reports whether a player with the camera of a preset, "" for their own view, can
// move by a control scheme, one of packet.ControlScheme*.
func CameraTakesScheme(preset string, scheme byte) bool {
	return scheme == packet.ControlSchemeLockedPlayerRelativeStrafe || slices.Contains(cameraSchemes[preset], scheme)
}
