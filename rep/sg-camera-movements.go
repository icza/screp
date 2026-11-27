// This file contains the types describing info parsed from the ShieldBattery custom section.

package rep

// SGCameraMovements models the data parsed from the sagi.gg launcher's Camera Movements custom section.
type SGCameraMovements struct {
	FormatVersion uint32

	CameraMovements []*CameraMovement
}

type CameraMovement struct {
	Frame  uint32
	Player uint8
	X      uint16
	Y      uint16
	Width  uint32 `json:",omitempty"` // Only present when viewport size changes
	Height uint32 `json:",omitempty"` // Only present when viewport size changes
}
