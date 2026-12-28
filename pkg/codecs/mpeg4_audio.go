package codecs

import (
	"github.com/bluenviron/mediacommon/v2/pkg/codecs/mpeg4audio"
)

// MPEG4Audio is a MPEG-4 Audio codec.
type MPEG4Audio struct {
	// Audio configuration. Its sample rate is positive when read by the HLS client.
	// A ChannelConfig of 0 is valid and indicates a Program Config Element.
	Config mpeg4audio.AudioSpecificConfig
}

// IsVideo returns whether the codec is a video one.
func (*MPEG4Audio) IsVideo() bool {
	return false
}

func (*MPEG4Audio) isCodec() {
}
