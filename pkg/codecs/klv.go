package codecs

// KLV is a KLV codec.
type KLV struct {
	// Whether the KLV stream is synchronous (has its own PES timestamps).
	// The HLS client reports false for asynchronous streams.
	Synchronous bool
}

// IsVideo implements Codec.
func (*KLV) IsVideo() bool {
	return false
}

func (*KLV) isCodec() {}
