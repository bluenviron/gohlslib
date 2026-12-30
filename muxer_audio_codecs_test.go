package gohlslib_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bluenviron/gohlslib/v2"
	"github.com/bluenviron/gohlslib/v2/pkg/codecs"
)

func TestMuxerMultipleAudioCodecs(t *testing.T) {
	aac := func(language string, isDefault bool) *gohlslib.Track {
		return &gohlslib.Track{
			Codec:     testAudioTrack.Codec,
			ClockRate: testAudioTrack.ClockRate,
			Language:  language,
			IsDefault: isDefault,
		}
	}

	opus := func(language string) *gohlslib.Track {
		return &gohlslib.Track{
			Codec:     &codecs.Opus{ChannelCount: 2},
			ClockRate: 48000,
			Language:  language,
		}
	}

	for _, ca := range []struct {
		name    string
		variant gohlslib.MuxerVariant
		tracks  []*gohlslib.Track
		content string
	}{
		{
			"video and one rendition per codec",
			gohlslib.MuxerVariantFMP4,
			[]*gohlslib.Track{testVideoTrack, aac("", false), opus("")},
			"#EXTM3U\n" +
				"#EXT-X-VERSION:10\n" +
				"#EXT-X-INDEPENDENT-SEGMENTS\n" +
				"\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"audio\",NAME=\"audio2\",AUTOSELECT=YES,DEFAULT=YES," +
				"URI=\"audio2_stream.m3u8\"\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"audio2\",NAME=\"audio2\",AUTOSELECT=YES,DEFAULT=YES," +
				"URI=\"audio3_stream.m3u8\"\n" +
				"\n" +
				"#EXT-X-STREAM-INF:BANDWIDTH=1168,AVERAGE-BANDWIDTH=1168,CODECS=\"avc1.42c028,mp4a.40.2\"," +
				"RESOLUTION=1920x1080,FRAME-RATE=30.000,AUDIO=\"audio\"\n" +
				"video1_stream.m3u8\n" +
				"#EXT-X-STREAM-INF:BANDWIDTH=1168,AVERAGE-BANDWIDTH=1168,CODECS=\"avc1.42c028,opus\"," +
				"RESOLUTION=1920x1080,FRAME-RATE=30.000,AUDIO=\"audio2\"\n" +
				"video1_stream.m3u8\n",
		},
		{
			"audio only",
			gohlslib.MuxerVariantLowLatency,
			[]*gohlslib.Track{aac("", false), opus("")},
			"#EXTM3U\n" +
				"#EXT-X-VERSION:10\n" +
				"#EXT-X-INDEPENDENT-SEGMENTS\n" +
				"\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"audio\",NAME=\"audio1\",AUTOSELECT=YES,DEFAULT=YES\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"audio2\",NAME=\"audio1\",AUTOSELECT=YES,DEFAULT=YES\n" +
				"\n" +
				"#EXT-X-STREAM-INF:BANDWIDTH=864,AVERAGE-BANDWIDTH=864,CODECS=\"mp4a.40.2\",AUDIO=\"audio\"\n" +
				"audio1_stream.m3u8\n" +
				"#EXT-X-STREAM-INF:BANDWIDTH=864,AVERAGE-BANDWIDTH=661,CODECS=\"opus\",AUDIO=\"audio2\"\n" +
				"audio2_stream.m3u8\n",
		},
		{
			"two languages per codec, default is the second one",
			gohlslib.MuxerVariantFMP4,
			[]*gohlslib.Track{testVideoTrack, aac("en", false), aac("de", true), opus("en"), opus("de")},
			"#EXTM3U\n" +
				"#EXT-X-VERSION:10\n" +
				"#EXT-X-INDEPENDENT-SEGMENTS\n" +
				"\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"audio\",LANGUAGE=\"en\",NAME=\"audio2\",AUTOSELECT=YES," +
				"URI=\"audio2_stream.m3u8\"\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"audio\",LANGUAGE=\"de\",NAME=\"audio3\",AUTOSELECT=YES," +
				"DEFAULT=YES,URI=\"audio3_stream.m3u8\"\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"audio2\",LANGUAGE=\"en\",NAME=\"audio2\",AUTOSELECT=YES," +
				"URI=\"audio4_stream.m3u8\"\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"audio2\",LANGUAGE=\"de\",NAME=\"audio3\",AUTOSELECT=YES," +
				"DEFAULT=YES,URI=\"audio5_stream.m3u8\"\n" +
				"\n" +
				"#EXT-X-STREAM-INF:BANDWIDTH=1168,AVERAGE-BANDWIDTH=1168,CODECS=\"avc1.42c028,mp4a.40.2\"," +
				"RESOLUTION=1920x1080,FRAME-RATE=30.000,AUDIO=\"audio\"\n" +
				"video1_stream.m3u8\n" +
				"#EXT-X-STREAM-INF:BANDWIDTH=1168,AVERAGE-BANDWIDTH=1168,CODECS=\"avc1.42c028,opus\"," +
				"RESOLUTION=1920x1080,FRAME-RATE=30.000,AUDIO=\"audio2\"\n" +
				"video1_stream.m3u8\n",
		},
		{
			"different languages per codec are not split",
			gohlslib.MuxerVariantFMP4,
			[]*gohlslib.Track{testVideoTrack, aac("en", false), opus("de")},
			"#EXTM3U\n" +
				"#EXT-X-VERSION:10\n" +
				"#EXT-X-INDEPENDENT-SEGMENTS\n" +
				"\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"audio\",LANGUAGE=\"en\",NAME=\"audio2\",AUTOSELECT=YES," +
				"DEFAULT=YES,URI=\"audio2_stream.m3u8\"\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"audio\",LANGUAGE=\"de\",NAME=\"audio3\",AUTOSELECT=YES," +
				"URI=\"audio3_stream.m3u8\"\n" +
				"\n" +
				"#EXT-X-STREAM-INF:BANDWIDTH=1168,AVERAGE-BANDWIDTH=1168,CODECS=\"avc1.42c028,mp4a.40.2,opus\"," +
				"RESOLUTION=1920x1080,FRAME-RATE=30.000,AUDIO=\"audio\"\n" +
				"video1_stream.m3u8\n",
		},
		{
			"single codec, audio listed before video",
			gohlslib.MuxerVariantFMP4,
			[]*gohlslib.Track{aac("", false), testVideoTrack},
			"#EXTM3U\n" +
				"#EXT-X-VERSION:10\n" +
				"#EXT-X-INDEPENDENT-SEGMENTS\n" +
				"\n" +
				"#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"audio\",NAME=\"audio1\",AUTOSELECT=YES,DEFAULT=YES," +
				"URI=\"audio1_stream.m3u8\"\n" +
				"\n" +
				"#EXT-X-STREAM-INF:BANDWIDTH=1168,AVERAGE-BANDWIDTH=1168,CODECS=\"mp4a.40.2,avc1.42c028\"," +
				"RESOLUTION=1920x1080,FRAME-RATE=30.000,AUDIO=\"audio\"\n" +
				"video2_stream.m3u8\n",
		},
	} {
		t.Run(ca.name, func(t *testing.T) {
			m := &gohlslib.Muxer{
				Variant:            ca.variant,
				SegmentCount:       7,
				SegmentMinDuration: 1 * time.Second,
				Tracks:             ca.tracks,
			}

			err := m.Start()
			require.NoError(t, err)
			defer m.Close()

			for i := range 4 {
				ntp := testTime.Add(time.Duration(i) * time.Second)

				for _, track := range ca.tracks {
					switch track.Codec.(type) {
					case *codecs.H264:
						err = m.WriteH264(track, ntp, int64(i)*90000, [][]byte{testH264SPS, testH264PPS, {5}})
					case *codecs.MPEG4Audio:
						err = m.WriteMPEG4Audio(track, ntp, int64(i)*44100, [][]byte{{1, 2, 3, 4}})
					case *codecs.Opus:
						err = m.WriteOpus(track, ntp, int64(i)*48000, [][]byte{{1, 2, 3, 4}})
					}
					require.NoError(t, err)
				}
			}

			byts, _, err := doRequest(m, "index.m3u8")
			require.NoError(t, err)
			require.Equal(t, ca.content, string(byts))
		})
	}
}
