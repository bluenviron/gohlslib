package gohlslib

import (
	"fmt"

	mp4codecs "github.com/bluenviron/mediacommon/v2/pkg/formats/mp4/codecs"

	"github.com/bluenviron/gohlslib/v2/pkg/codecs"
)

func fromFMP4(in mp4codecs.Codec) (codecs.Codec, error) {
	switch in := in.(type) {
	case *mp4codecs.AV1:
		return &codecs.AV1{
			SequenceHeader: in.SequenceHeader,
		}, nil

	case *mp4codecs.VP9:
		if in.Profile > 3 {
			return nil, fmt.Errorf("invalid VP9 profile: %d", in.Profile)
		}
		if in.BitDepth != 8 && in.BitDepth != 10 && in.BitDepth != 12 {
			return nil, fmt.Errorf("invalid VP9 bit depth: %d", in.BitDepth)
		}
		if in.ChromaSubsampling > 3 {
			return nil, fmt.Errorf("invalid VP9 chroma subsampling: %d", in.ChromaSubsampling)
		}
		return &codecs.VP9{
			Width:             in.Width,
			Height:            in.Height,
			Profile:           in.Profile,
			BitDepth:          in.BitDepth,
			ChromaSubsampling: in.ChromaSubsampling,
			ColorRange:        in.ColorRange,
		}, nil

	case *mp4codecs.H265:
		return &codecs.H265{
			VPS: in.VPS,
			SPS: in.SPS,
			PPS: in.PPS,
		}, nil

	case *mp4codecs.H264:
		return &codecs.H264{
			SPS: in.SPS,
			PPS: in.PPS,
		}, nil

	case *mp4codecs.Opus:
		if in.ChannelCount == 0 {
			return nil, fmt.Errorf("invalid Opus output channel count: 0")
		}
		return &codecs.Opus{
			ChannelCount: in.ChannelCount,
		}, nil

	case *mp4codecs.MPEG4Audio:
		return &codecs.MPEG4Audio{
			Config: in.Config,
		}, nil

	case *mp4codecs.FLAC:
		if in.StreamInfo.BitDepth < 4 {
			return nil, fmt.Errorf("invalid FLAC bit depth: %d", in.StreamInfo.BitDepth)
		}
		return &codecs.FLAC{
			StreamInfo: in.StreamInfo,
		}, nil
	}

	return nil, fmt.Errorf("unsupported fMP4 codec: %T", in)
}

func toFMP4(in codecs.Codec) mp4codecs.Codec {
	switch in := in.(type) {
	case *codecs.AV1:
		return &mp4codecs.AV1{
			SequenceHeader: in.SequenceHeader,
		}

	case *codecs.VP9:
		return &mp4codecs.VP9{
			Width:             in.Width,
			Height:            in.Height,
			Profile:           in.Profile,
			BitDepth:          in.BitDepth,
			ChromaSubsampling: in.ChromaSubsampling,
			ColorRange:        in.ColorRange,
		}

	case *codecs.H265:
		return &mp4codecs.H265{
			VPS: in.VPS,
			SPS: in.SPS,
			PPS: in.PPS,
		}

	case *codecs.H264:
		return &mp4codecs.H264{
			SPS: in.SPS,
			PPS: in.PPS,
		}

	case *codecs.Opus:
		return &mp4codecs.Opus{
			ChannelCount: in.ChannelCount,
		}

	case *codecs.MPEG4Audio:
		return &mp4codecs.MPEG4Audio{
			Config: in.Config,
		}

	case *codecs.FLAC:
		return &mp4codecs.FLAC{
			StreamInfo: in.StreamInfo,
		}
	}

	return nil
}
