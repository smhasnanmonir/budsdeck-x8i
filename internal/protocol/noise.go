package protocol

import "fmt"

// Noise mode and level bounds on the X8i.
const (
	NoiseModeMin = 0
	NoiseModeMax = 2
	LevelMin     = 0
	LevelMax     = 3
)

// NoiseReading is the decoded 2B 2A payload, in read order: level, mode.
type NoiseReading struct {
	Level uint8
	Mode  uint8
}

// BuildNoiseQuery builds the noise state read (2B 2A).
func BuildNoiseQuery() Frame {
	return NewFrame(OpNoiseRead, MustTLV(1, nil))
}

// ParseNoise decodes a 2B 2A reply: tag 1 holds [level, mode].
func ParseNoise(f Frame) (NoiseReading, error) {
	if f.Op() != OpNoiseRead {
		return NoiseReading{}, fmt.Errorf("protocol: noise reply has op %s, want %s", OpString(f.Op()), OpString(OpNoiseRead))
	}
	tlvs, err := DecodeTLVs(f.Payload)
	if err != nil {
		return NoiseReading{}, fmt.Errorf("noise: %w", err)
	}
	raw, ok := FindTLV(tlvs, 1)
	if !ok {
		return NoiseReading{}, fmt.Errorf("noise: reply has no tag 1: %w", ErrMalformedTLV)
	}
	if len(raw) != 2 {
		return NoiseReading{}, fmt.Errorf("noise: tag 1 must hold 2 bytes, got %d", len(raw))
	}
	r := NoiseReading{Level: raw[0], Mode: raw[1]}
	if r.Mode > NoiseModeMax {
		return NoiseReading{}, fmt.Errorf("noise: mode %d is out of range 0..%d", r.Mode, NoiseModeMax)
	}
	if r.Level > LevelMax {
		return NoiseReading{}, fmt.Errorf("noise: level %d is out of range 0..%d", r.Level, LevelMax)
	}
	return r, nil
}

// BuildNoiseWrite builds the noise control write (2B 04). The wire order is
// reversed compared with the read: tag 1 holds [mode, level]. Mode and level
// are validated before a frame is built.
func BuildNoiseWrite(mode, level uint8) (Frame, error) {
	if mode > NoiseModeMax {
		return Frame{}, fmt.Errorf("protocol: noise mode %d is out of range 0..%d", mode, NoiseModeMax)
	}
	if level > LevelMax {
		return Frame{}, fmt.Errorf("protocol: noise level %d is out of range 0..%d", level, LevelMax)
	}
	return NewFrame(OpNoiseWrite, MustTLV(1, []byte{mode, level})), nil
}
