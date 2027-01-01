package mixedreceiver

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	except      []string
	testSupport pass.Globs
}

func defaultExceptions() []string {
	return []string{
		"Marshal*", "Unmarshal*", "Scan*", "*Value", "AppendText", "AppendBinary",
		"GobEncode", "GobDecode", "String", "GoString", "Format", "Error", "Unwrap",
		"Is", "As", "IsZero", "Len", "Less", "Swap",
		"Set(string) error", "Type() string", "Get() any", "IsBoolFlag() bool", "ServeHTTP",
		"EncodeMsgpack", "DecodeMsgpack", "EncodeMsg", "DecodeMsg", "Msgsize",
		"CodecEncodeSelf", "CodecDecodeSelf", "EncodeRLP", "DecodeRLP", "EncodeValues",
		"ProtoMessage()", "ProtoReflect() protoreflect.Message",
		"Push(any)", "Pop() any",
		"Read([]byte) (int, error)", "Write([]byte) (int, error)", "Close() error",
		"Seek(int64, int) (int64, error)", "ReadFrom(io.Reader) (int64, error)",
		"WriteTo(io.Writer) (int64, error)",
		"RoundTrip(*http.Request) (*http.Response, error)",
		"Enabled(context.Context, slog.Level) bool",
		"Handle(context.Context, slog.Record) error",
		"WithAttrs([]slog.Attr) slog.Handler", "WithGroup(string) slog.Handler",
		"SetDimensions([]ArrayDimension) error", "SetDimensions([]pgtype.ArrayDimension) error",
		"Dimensions() []ArrayDimension", "Dimensions() []pgtype.ArrayDimension",
		"Index(int) any", "IndexType() any", "SetLen(int) error", "IsNull() bool",
		"Bounds() (any, any)",
		"BoundTypes() (BoundType, BoundType)",
		"BoundTypes() (pgtype.BoundType, pgtype.BoundType)",
		"SetBoundTypes(BoundType, BoundType) error",
		"SetBoundTypes(pgtype.BoundType, pgtype.BoundType) error",
	}
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			"except",
			"methods an interface dictates, never counted; adds to the default list",
			defaultExceptions(),
			func(cfg *settings, value []string) {
				cfg.except = append(defaultExceptions(), value...)
			},
		),
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
	)
}
