package data

import (
	_ "embed"
	"fmt"

	"github.com/helix-bedrock/protocol/packet"
)

// joinPacket decodes the payload of a packet BDS sends every joining player; what names it in
// the error.
func joinPacket[T any, P interface {
	*T
	packet.Packet
}](payload []byte, what string) (P, error) {
	pk := P(new(T))
	if err := decodePacket(pk, payload, 0); err != nil {
		return nil, fmt.Errorf("data: %s: %w", what, err)
	}
	return pk, nil
}

//go:embed files/bds/packets/camera_presets.bin
var cameraPresets []byte

// CameraPresets returns the CameraPresets packet BDS sends joining players: the cameras
// /camera may set, each known to the client by its place in the list.
func CameraPresets() (*packet.CameraPresets, error) {
	return joinPacket[packet.CameraPresets](cameraPresets, "camera presets")
}

//go:embed files/bds/packets/camera_aim_assist_presets.bin
var cameraAimAssistPresets []byte

// DefaultAimAssistPreset is the aim assist preset a player gets when /aimassist names none.
const DefaultAimAssistPreset = "minecraft:aim_assist_default"

// CameraAimAssistPresets returns the CameraAimAssistPresets packet BDS sends joining players:
// what the aim assist of a camera turns to.
func CameraAimAssistPresets() (*packet.CameraAimAssistPresets, error) {
	return joinPacket[packet.CameraAimAssistPresets](cameraAimAssistPresets, "camera aim assist presets")
}

//go:embed files/bds/packets/camera_splines.bin
var cameraSplines []byte

// CameraSplines returns the CameraSpline packet BDS sends joining players: the paths a camera
// may follow, none in vanilla.
func CameraSplines() (*packet.CameraSpline, error) {
	return joinPacket[packet.CameraSpline](cameraSplines, "camera splines")
}
