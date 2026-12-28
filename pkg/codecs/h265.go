package codecs

// H265 is a H265 codec.
type H265 struct {
	// Video parameter set. It is non-empty when read by the HLS client.
	VPS []byte

	// Sequence parameter set. It is non-empty when read by the HLS client.
	SPS []byte

	// Picture parameter set. It is non-empty when read by the HLS client.
	PPS []byte
}

// IsVideo returns whether the codec is a video one.
func (*H265) IsVideo() bool {
	return true
}

func (*H265) isCodec() {
}
