package codecs

import "github.com/bluenviron/mediacommon/v2/pkg/codecs/flac"

// FLAC is a FLAC codec.
type FLAC struct {
	// STREAMINFO metadata. It is non-nil and has a positive sample rate and a bit
	// depth between 4 and 32 when read by the HLS client. Frame sizes, total
	// sample count and MD5 may be zero to indicate that they are unknown.
	StreamInfo *flac.StreamInfo
}

// IsVideo returns whether the codec is a video one.
func (*FLAC) IsVideo() bool {
	return false
}

func (*FLAC) isCodec() {
}
