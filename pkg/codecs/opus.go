package codecs

// Opus is a Opus codec.
type Opus struct {
	// Number of output channels, in [1, 255] when read by the HLS client.
	ChannelCount int
}

// IsVideo returns whether the codec is a video one.
func (*Opus) IsVideo() bool {
	return false
}

func (*Opus) isCodec() {
}
