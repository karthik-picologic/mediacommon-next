package codecs

// SCTE35 is a SCTE-35 codec - splice_info_section messages carried
// directly on a TS stream tagged with stream_type 0x86 (ANSI/SCTE 35),
// distinct from KLV: a SCTE-35 PID's payload is the raw, self-framed
// splice_info_section (starting with table_id 0xFC), not a generic
// KLV-wrapped value.
type SCTE35 struct{}

// IsVideo implements Codec.
func (*SCTE35) IsVideo() bool {
	return false
}

func (*SCTE35) isCodec() {}
