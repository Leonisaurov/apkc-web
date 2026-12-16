package nativearm64

import (
	"fmt"
	"os"
)

// Explicit diagnostic of a platform without an audio resource, NOT an
// implementation of OpenSL ES. An APK may use its own documented fallback.
// Normal runs continue to execute the real Android OpenSL ES library.
func guestAudioUnavailablePolicy() bool {
	return os.Getenv("APKC_NATIVE_AUDIO_UNAVAILABLE") == "1"
}

func (r *Guest) audioUnavailableImport(req ImportRequirement, needed []string) bool {
	if !r.audioUnavailable || req.Name != "slCreateEngine" { return false }
	if req.Library != "" { return req.Library == "libOpenSLES.so" }
	for _, name := range needed {
		if name == "libOpenSLES.so" { return true }
	}
	return false
}

func (r *Guest) rejectUnavailableAudio(c *CPU) error {
	if !r.audioUnavailable { return fmt.Errorf("audio-unavailable policy is disabled") }
	if c.X[0] == 0 || c.Memory.WriteUint(c.X[0],8,0) != nil {
		c.X[0] = 2 // SL_RESULT_PARAMETER_INVALID
		return nil
	}
	r.recordGuestDiagnostic("OpenSL ES slCreateEngine: SL_RESULT_RESOURCE_ERROR (explicit unavailable-device policy; no engine allocated)")
	c.X[0] = 4 // SL_RESULT_RESOURCE_ERROR
	return nil
}
