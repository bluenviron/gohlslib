package codecs

// VP9 is a VP9 codec.
type VP9 struct {
	// Width in pixels. It is positive when read by the HLS client.
	Width int

	// Height in pixels. It is positive when read by the HLS client.
	Height int

	// Codec profile. It is between 0 and 3 when read by the HLS client.
	Profile uint8

	// Bits per component. It is 8, 10 or 12 when read by the HLS client.
	BitDepth uint8

	// Chroma subsampling code. It is between 0 and 3 when read by the HLS client.
	ChromaSubsampling uint8

	// Whether the video uses the full color range instead of the limited range.
	ColorRange bool
}

// IsVideo returns whether the codec is a video one.
func (*VP9) IsVideo() bool {
	return true
}

func (*VP9) isCodec() {
}
