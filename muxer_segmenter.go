package gohlslib

import (
	"fmt"
	"reflect"
	"time"

	"github.com/bluenviron/mediacommon/v2/pkg/codecs/av1"
	"github.com/bluenviron/mediacommon/v2/pkg/codecs/h264"
	"github.com/bluenviron/mediacommon/v2/pkg/codecs/h265"
	"github.com/bluenviron/mediacommon/v2/pkg/codecs/mpeg4audio"
	"github.com/bluenviron/mediacommon/v2/pkg/codecs/opus"
	"github.com/bluenviron/mediacommon/v2/pkg/codecs/vp9"
	"github.com/bluenviron/mediacommon/v2/pkg/formats/fmp4"

	"github.com/bluenviron/gohlslib/v2/pkg/codecs"
)

func multiplyAndDivide(v, m, d int64) int64 {
	secs := v / d
	dec := v % d
	return (secs*m + dec*m/d)
}

func multiplyAndDivide2(v, m, d time.Duration) time.Duration {
	secs := v / d
	dec := v % d
	return (secs*m + dec*m/d)
}

func durationToTimestamp(d time.Duration, clockRate int) int64 {
	return multiplyAndDivide(int64(d), int64(clockRate), int64(time.Second))
}

func timestampToDuration(d int64, clockRate int) time.Duration {
	return multiplyAndDivide2(time.Duration(d), time.Second, time.Duration(clockRate))
}

func videoSize(codec codecs.Codec) (int, int, bool) {
	switch codec := codec.(type) {
	case *codecs.AV1:
		var sh av1.SequenceHeader
		err := sh.Unmarshal(codec.SequenceHeader)
		if err != nil {
			return 0, 0, false
		}
		return sh.Width(), sh.Height(), true

	case *codecs.VP9:
		return codec.Width, codec.Height, true

	case *codecs.H265:
		var sps h265.SPS
		err := sps.Unmarshal(codec.SPS)
		if err != nil {
			return 0, 0, false
		}
		return sps.Width(), sps.Height(), true

	case *codecs.H264:
		var sps h264.SPS
		err := sps.Unmarshal(codec.SPS)
		if err != nil {
			return 0, 0, false
		}
		return sps.Width(), sps.Height(), true
	}

	return 0, 0, false
}

func videoSizeChanged(prev codecs.Codec, next codecs.Codec) bool {
	prevWidth, prevHeight, ok := videoSize(prev)
	if !ok {
		return false
	}

	nextWidth, nextHeight, ok := videoSize(next)
	if !ok {
		return false
	}

	return prevWidth != nextWidth || prevHeight != nextHeight
}

func copyCodec(dest codecs.Codec, src codecs.Codec) {
	switch dest := dest.(type) {
	case *codecs.AV1:
		*dest = *src.(*codecs.AV1)

	case *codecs.VP9:
		*dest = *src.(*codecs.VP9)

	case *codecs.H265:
		*dest = *src.(*codecs.H265)

	case *codecs.H264:
		*dest = *src.(*codecs.H264)
	}
}

func partDurationIsCompatible(partDuration time.Duration, sampleDuration time.Duration) bool {
	if sampleDuration > partDuration {
		return false
	}

	f := (partDuration / sampleDuration)
	if (partDuration % sampleDuration) != 0 {
		f++
	}
	f *= sampleDuration

	return partDuration > ((f * 85) / 100)
}

func partDurationIsCompatibleWithAll(partDuration time.Duration, sampleDurations map[time.Duration]struct{}) bool {
	for sd := range sampleDurations {
		if !partDurationIsCompatible(partDuration, sd) {
			return false
		}
	}
	return true
}

func findCompatiblePartDuration(
	minPartDuration time.Duration,
	sampleDurations map[time.Duration]struct{},
) time.Duration {
	i := minPartDuration
	for ; i < 5*time.Second; i += 5 * time.Millisecond {
		if partDurationIsCompatibleWithAll(i, sampleDurations) {
			break
		}
	}
	return i
}

type fmp4AugmentedSample struct {
	fmp4.Sample
	dts int64
	ntp time.Time
}

type muxerSegmenterParent interface {
	createFirstSegment(nextDTS time.Duration, nextNTP time.Time) error
	rotateSegments(nextDTS time.Duration, nextNTP time.Time) error
	rotateParts(nextDTS time.Duration) error
}

type muxerSegmenter struct {
	variant            MuxerVariant
	segmentMinDuration time.Duration
	partMinDuration    time.Duration
	parent             muxerSegmenterParent

	fmp4SampleDurations            map[time.Duration]struct{} // low-latency only
	fmp4AdjustedPartDuration       time.Duration              // low-latency only
	fmp4FreezeAdjustedPartDuration bool                       // low-latency only
}

func (s *muxerSegmenter) initialize() {
	if s.variant != MuxerVariantMPEGTS {
		s.fmp4SampleDurations = make(map[time.Duration]struct{})
	}
}

// updateCodec stores in-stream parameters.
// Once the init file is present, parameters are ignored unless the video size changes.
// In this case, they are applied when switching to the next segment.
func (s *muxerSegmenter) updateCodec(track *muxerTrack, codec codecs.Codec) {
	track.nextCodec = nil

	if reflect.DeepEqual(track.Codec, codec) {
		return
	}

	switch {
	case track.fmp4NextSample != nil && videoSizeChanged(track.Codec, codec):
		track.nextCodec = codec

	case !track.stream.initFilePresent:
		copyCodec(track.Codec, codec)
	}
}

func (s *muxerSegmenter) writeAV1(
	track *muxerTrack,
	ntp time.Time,
	pts int64,
	tu [][]byte,
) error {
	randomAccess := false

	for _, obu := range tu {
		typ := av1.OBUType((obu[0] >> 3) & 0b1111)

		if typ == av1.OBUTypeSequenceHeader {
			randomAccess = true
			s.updateCodec(track, &codecs.AV1{SequenceHeader: obu})
		}
	}

	bs, err := av1.Bitstream(tu).Marshal()
	if err != nil {
		return err
	}

	return s.fmp4WriteSample(
		track,
		randomAccess,
		&fmp4AugmentedSample{
			Sample: fmp4.Sample{
				IsNonSyncSample: !randomAccess,
				Payload:         bs,
			},
			dts: pts,
			ntp: ntp,
		})
}

func (s *muxerSegmenter) writeVP9(
	track *muxerTrack,
	ntp time.Time,
	pts int64,
	frame []byte,
) error {
	var h vp9.Header
	err := h.Unmarshal(frame)
	if err != nil {
		return err
	}

	randomAccess := false

	if !h.NonKeyFrame {
		randomAccess = true
		s.updateCodec(track, &codecs.VP9{
			Width:             h.Width(),
			Height:            h.Height(),
			Profile:           h.Profile,
			BitDepth:          h.ColorConfig.BitDepth,
			ChromaSubsampling: h.ChromaSubsampling(),
			ColorRange:        h.ColorConfig.ColorRange,
		})
	}

	// skip samples silently until we find one with a random access point
	if !track.firstRandomAccessReceived {
		if !randomAccess {
			return nil
		}
		track.firstRandomAccessReceived = true
	}

	return s.fmp4WriteSample(
		track,
		randomAccess,
		&fmp4AugmentedSample{
			Sample: fmp4.Sample{
				IsNonSyncSample: !randomAccess,
				Payload:         frame,
			},
			dts: pts,
			ntp: ntp,
		})
}

func (s *muxerSegmenter) writeH265(
	track *muxerTrack,
	ntp time.Time,
	pts int64,
	au [][]byte,
) error {
	codec := *track.Codec.(*codecs.H265)
	if track.nextCodec != nil {
		codec = *track.nextCodec.(*codecs.H265)
	}
	paramsPresent := false
	randomAccess := h265.IsRandomAccess(au)

	for _, nalu := range au {
		typ := h265.NALUType((nalu[0] >> 1) & 0b111111)

		switch typ {
		case h265.NALUType_VPS_NUT:
			codec.VPS = nalu
			paramsPresent = true

		case h265.NALUType_SPS_NUT:
			codec.SPS = nalu
			paramsPresent = true

		case h265.NALUType_PPS_NUT:
			codec.PPS = nalu
			paramsPresent = true
		}
	}

	if paramsPresent {
		s.updateCodec(track, &codec)
	}

	// skip samples silently until we find one with a random access point
	if !track.firstRandomAccessReceived {
		if !randomAccess {
			return nil
		}

		track.firstRandomAccessReceived = true
		track.h265DTSExtractor = &h265.DTSExtractor{}
		track.h265DTSExtractor.Initialize()
	}

	dts, err := track.h265DTSExtractor.Extract(au, pts)
	if err != nil {
		return fmt.Errorf("unable to extract DTS: %w", err)
	}

	avcc, err := h264.AVCC(au).Marshal()
	if err != nil {
		return err
	}

	return s.fmp4WriteSample(
		track,
		randomAccess,
		&fmp4AugmentedSample{
			Sample: fmp4.Sample{
				PTSOffset:       int32(pts - dts),
				IsNonSyncSample: !randomAccess,
				Payload:         avcc,
			},
			dts: dts,
			ntp: ntp,
		})
}

func (s *muxerSegmenter) writeH264(
	track *muxerTrack,
	ntp time.Time,
	pts int64,
	au [][]byte,
) error {
	codec := *track.Codec.(*codecs.H264)
	if track.nextCodec != nil {
		codec = *track.nextCodec.(*codecs.H264)
	}
	paramsPresent := false
	randomAccess := h264.IsRandomAccess(au)

	for _, nalu := range au {
		typ := h264.NALUType(nalu[0] & 0x1F)

		switch typ {
		case h264.NALUTypeSPS:
			codec.SPS = nalu
			paramsPresent = true

		case h264.NALUTypePPS:
			codec.PPS = nalu
			paramsPresent = true
		}
	}

	if paramsPresent {
		s.updateCodec(track, &codec)
	}

	// skip samples silently until we find one with a random access point
	if !track.firstRandomAccessReceived {
		if !randomAccess {
			return nil
		}

		track.firstRandomAccessReceived = true
		track.h264DTSExtractor = &h264.DTSExtractor{}
		track.h264DTSExtractor.Initialize()
	}

	dts, err := track.h264DTSExtractor.Extract(au, pts)
	if err != nil {
		return fmt.Errorf("unable to extract DTS: %w", err)
	}

	if s.variant == MuxerVariantMPEGTS {
		if track.stream.nextSegment == nil {
			err = s.parent.createFirstSegment(timestampToDuration(dts, track.ClockRate), ntp)
			if err != nil {
				return err
			}
		} else if randomAccess && // switch segment
			((timestampToDuration(dts, track.ClockRate) -
				track.stream.nextSegment.(*muxerSegmentMPEGTS).startDTS) >= s.segmentMinDuration) {
			err = s.parent.rotateSegments(timestampToDuration(dts, track.ClockRate), ntp)
			if err != nil {
				return err
			}
		}

		err = track.stream.nextSegment.(*muxerSegmentMPEGTS).writeH264(
			track,
			pts,
			dts,
			au,
		)
		if err != nil {
			return err
		}

		return nil
	}

	avcc, err := h264.AVCC(au).Marshal()
	if err != nil {
		return err
	}

	return s.fmp4WriteSample(
		track,
		randomAccess,
		&fmp4AugmentedSample{
			Sample: fmp4.Sample{
				PTSOffset:       int32(pts - dts),
				IsNonSyncSample: !randomAccess,
				Payload:         avcc,
			},
			dts: dts,
			ntp: ntp,
		})
}

func (s *muxerSegmenter) writeOpus(
	track *muxerTrack,
	ntp time.Time,
	pts int64,
	packets [][]byte,
) error {
	for _, packet := range packets {
		err := s.fmp4WriteSample(
			track,
			true,
			&fmp4AugmentedSample{
				Sample: fmp4.Sample{
					Payload: packet,
				},
				dts: pts,
				ntp: ntp,
			},
		)
		if err != nil {
			return err
		}

		deltaT := opus.PacketDuration2(packet)
		ntp = ntp.Add(timestampToDuration(deltaT, 48000))
		pts += deltaT
	}

	return nil
}

func (s *muxerSegmenter) writeFLAC(
	track *muxerTrack,
	ntp time.Time,
	pts int64,
	frame []byte,
) error {
	return s.fmp4WriteSample(
		track,
		true,
		&fmp4AugmentedSample{
			Sample: fmp4.Sample{
				Payload: frame,
			},
			dts: pts,
			ntp: ntp,
		},
	)
}

func (s *muxerSegmenter) writeMPEG4Audio(
	track *muxerTrack,
	ntp time.Time,
	pts int64,
	aus [][]byte,
) error {
	if s.variant == MuxerVariantMPEGTS {
		if track.isLeading {
			if track.stream.nextSegment == nil {
				err := s.parent.createFirstSegment(timestampToDuration(pts, track.ClockRate), ntp)
				if err != nil {
					return err
				}
			} else if (timestampToDuration(pts, track.ClockRate) -
				track.stream.nextSegment.(*muxerSegmentMPEGTS).startDTS) >= s.segmentMinDuration { // switch segment
				err := s.parent.rotateSegments(timestampToDuration(pts, track.ClockRate), ntp)
				if err != nil {
					return err
				}
			}
		} else {
			// wait for the video track
			if track.stream.nextSegment == nil {
				return nil
			}
		}

		err := track.stream.nextSegment.(*muxerSegmentMPEGTS).writeMPEG4Audio(track, pts, aus)
		if err != nil {
			return err
		}

		return nil
	}

	for i, au := range aus {
		auNTP := ntp.Add(time.Duration(i) * mpeg4audio.SamplesPerAccessUnit *
			time.Second / time.Duration(track.ClockRate))
		auPTS := pts + int64(i)*mpeg4audio.SamplesPerAccessUnit

		err := s.fmp4WriteSample(
			track,
			true,
			&fmp4AugmentedSample{
				Sample: fmp4.Sample{
					Payload: au,
				},
				dts: auPTS,
				ntp: auNTP,
			},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *muxerSegmenter) writeKLV(
	track *muxerTrack,
	_ time.Time,
	pts int64,
	data []byte,
) error {
	if s.variant != MuxerVariantMPEGTS {
		return fmt.Errorf("KLV tracks are only supported with MPEG-TS muxer variant")
	}

	// wait for the leading track to create the first segment
	if track.stream.nextSegment == nil {
		return nil
	}

	seg, ok := track.stream.nextSegment.(*muxerSegmentMPEGTS)
	if !ok {
		return fmt.Errorf("unexpected segment type %T for KLV track", track.stream.nextSegment)
	}

	return seg.writeKLV(track, pts, data)
}

// iPhone iOS fails if part durations are less than 85% of maximum part duration.
// find a part duration that is compatible with all sample durations
func (s *muxerSegmenter) fmp4AdjustPartDuration(sampleDuration time.Duration) {
	if s.variant != MuxerVariantLowLatency || s.fmp4FreezeAdjustedPartDuration {
		return
	}

	// avoid a crash by skipping invalid durations
	if sampleDuration == 0 {
		return
	}

	if _, ok := s.fmp4SampleDurations[sampleDuration]; !ok {
		s.fmp4SampleDurations[sampleDuration] = struct{}{}
		s.fmp4AdjustedPartDuration = findCompatiblePartDuration(
			s.partMinDuration,
			s.fmp4SampleDurations,
		)
	}
}

func (s *muxerSegmenter) fmp4WriteSample(
	track *muxerTrack,
	randomAccess bool,
	sample *fmp4AugmentedSample,
) error {
	// add a starting DTS to avoid a negative BaseTime
	sample.dts += durationToTimestamp(fmp4StartDTS, track.ClockRate)

	// BaseTime is still negative, this is not supported by fMP4
	if sample.dts < 0 {
		return fmt.Errorf("sample timestamp is impossible to handle")
	}

	// put samples into a queue in order to compute the sample duration
	sample, track.fmp4NextSample = track.fmp4NextSample, sample
	if sample == nil {
		return nil
	}

	duration := track.fmp4NextSample.dts - sample.dts
	if duration < 0 {
		track.fmp4NextSample.dts = sample.dts
		duration = 0
	}

	sample.Duration = uint32(duration)

	if track.isLeading {
		// create first segment
		if track.stream.nextSegment == nil {
			err := s.parent.createFirstSegment(timestampToDuration(sample.dts, track.ClockRate), sample.ntp)
			if err != nil {
				return err
			}
		}
	} else {
		// wait for the leading track
		if track.stream.nextSegment == nil {
			return nil
		}
	}

	if track.isLeading {
		s.fmp4AdjustPartDuration(timestampToDuration(int64(sample.Duration), track.ClockRate))
	}

	err := track.stream.nextPart.writeSample(
		track,
		sample,
	)
	if err != nil {
		return err
	}

	if track.isLeading {
		segmentDuration := timestampToDuration(track.fmp4NextSample.dts, track.ClockRate) -
			track.stream.nextSegment.(*muxerSegmentFMP4).startDTS

		// switch segment
		if randomAccess && (segmentDuration >= s.segmentMinDuration ||
			(track.nextCodec != nil && segmentDuration > 0)) {
			err = s.parent.rotateSegments(timestampToDuration(track.fmp4NextSample.dts, track.ClockRate),
				track.fmp4NextSample.ntp)
			if err != nil {
				return err
			}

			s.fmp4FreezeAdjustedPartDuration = true

			// switch part
		} else if (s.variant == MuxerVariantLowLatency) &&
			(timestampToDuration(track.fmp4NextSample.dts, track.ClockRate)-
				track.stream.nextPart.startDTS) >= s.fmp4AdjustedPartDuration {
			err = s.parent.rotateParts(timestampToDuration(track.fmp4NextSample.dts, track.ClockRate))
			if err != nil {
				return err
			}
		}
	}

	return nil
}
