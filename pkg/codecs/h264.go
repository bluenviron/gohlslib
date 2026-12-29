package codecs

// H264 is a H264 codec.
type H264 struct {
	// Sequence parameter set. The HLS client reports a non-empty value for fMP4
	// and nil for MPEG-TS, where parameter sets are carried in-band.
	SPS []byte

	// Picture parameter set. The HLS client reports a non-empty value for fMP4
	// and nil for MPEG-TS, where parameter sets are carried in-band.
	PPS []byte
}

// IsVideo returns whether the codec is a video one.
func (*H264) IsVideo() bool {
	return true
}

func (*H264) isCodec() {
}
