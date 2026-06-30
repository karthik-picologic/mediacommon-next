package mpegts

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/bluenviron/mediacommon/v2/pkg/formats/mpegts/codecs"
	"github.com/stretchr/testify/require"
)

// TestSCTE35RoundTrip writes a SCTE-35 splice_info_section (the real bytes
// produced by mediamtx-next's internal/scte35.EncodeSpliceInsert, confirmed
// byte-for-byte against a real threefive-generated reference cue) through
// Writer and reads it back through Reader, confirming both that the PMT
// stream_type is correctly set to 0x86 and that the raw splice bytes
// survive unmodified - this is the gap that blocked SCTE-35 cues from
// being recognized in MPEG-TS output before this fork (they previously had
// no stream_type 0x86 case at all, so a SCTE-35 PID would either be
// silently dropped on read, or (if forced through the generic KLV path)
// arrive wrapped in KLV framing that a real SCTE-35 parser like threefive's
// would not recognize).
func TestSCTE35RoundTrip(t *testing.T) {
	spliceBytes := []byte{
		0xfc, 0x30, 0x1b, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0xff, 0xf0, 0x0a, 0x05, 0x00, 0x00,
		0x00, 0x64, 0x7f, 0xdf, 0x00, 0x64, 0x00, 0x00,
		0x00, 0x00, 0xb6, 0xfe, 0xfb, 0xed,
	}

	var buf bytes.Buffer
	w := &Writer{
		W: &buf,
		Tracks: []*Track{
			{
				Codec: &codecs.SCTE35{},
			},
		},
	}
	err := w.Initialize()
	require.NoError(t, err)

	err = w.WriteSCTE35(w.Tracks[0], 90000, spliceBytes)
	require.NoError(t, err)

	r, err := NewReader(&buf)
	require.NoError(t, err)

	require.Len(t, r.Tracks(), 1)
	_, ok := r.Tracks()[0].Codec.(*codecs.SCTE35)
	require.True(t, ok, "expected codec to be recognized as SCTE35, got %T", r.Tracks()[0].Codec)

	var gotPTS int64
	var gotSplice []byte
	r.OnDataSCTE35(r.Tracks()[0], func(pts int64, splice []byte) error {
		gotPTS = pts
		gotSplice = splice
		return nil
	})

	for {
		err = r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)
	}

	require.Equal(t, int64(90000), gotPTS)
	require.Equal(t, spliceBytes, gotSplice)
}
