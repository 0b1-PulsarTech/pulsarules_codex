package mixedreceiver

import (
	"slices"
	"testing"
)

func TestAnalyze_DefaultExceptions(t *testing.T) {
	t.Parallel()

	testCases := []struct{ name, method string }{
		{name: "a json marshaler", method: "MarshalJSON() ([]byte, error)"},
		{name: "a json unmarshaler", method: "UnmarshalJSON(raw []byte) error"},
		{name: "an sql scanner", method: "Scan(raw any) error"},
		{name: "a driver valuer", method: "Value() (any, error)"},
		{name: "a text appender", method: "AppendText(raw []byte) ([]byte, error)"},
		{name: "a binary appender", method: "AppendBinary(raw []byte) ([]byte, error)"},
		{name: "a gob encoder", method: "GobEncode() ([]byte, error)"},
		{name: "a gob decoder", method: "GobDecode(raw []byte) error"},
		{name: "a stringer", method: "String() string"},
		{name: "a go stringer", method: "GoString() string"},
		{name: "a formatter", method: "Format(state fmt.State, verb rune)"},
		{name: "an error", method: "Error() string"},
		{name: "a wrapper of an error", method: "Unwrap() error"},
		{name: "an errors.Is hook", method: "Is(target error) bool"},
		{name: "an errors.As hook", method: "As(target any) bool"},
		{name: "a zero check", method: "IsZero() bool"},
		{name: "a sort length", method: "Len() int"},
		{name: "a sort order", method: "Less(left, right int) bool"},
		{name: "a sort swap", method: "Swap(left, right int)"},
		{name: "a flag value setter", method: "Set(text string) error"},
		{name: "a flag value type", method: "Type() string"},
		{name: "an http handler", method: "ServeHTTP(out http.ResponseWriter, req *http.Request)"},
		{name: "a msgpack encoder", method: "EncodeMsgpack(enc *msgpack.Encoder) error"},
		{name: "a msgpack decoder", method: "DecodeMsgpack(dec *msgpack.Decoder) error"},
		{name: "a generated msgp encoder", method: "EncodeMsg(out *msgp.Writer) (err error)"},
		{name: "a generated msgp decoder", method: "DecodeMsg(in *msgp.Reader) (err error)"},
		{name: "a msgp size", method: "Msgsize() int"},
		{name: "a codec encoder", method: "CodecEncodeSelf(enc *codec.Encoder)"},
		{name: "a codec decoder", method: "CodecDecodeSelf(dec *codec.Decoder)"},
		{name: "an rlp encoder", method: "EncodeRLP(out io.Writer) error"},
		{name: "an rlp decoder", method: "DecodeRLP(in *rlp.Stream) error"},
		{name: "a query encoder", method: "EncodeValues(key string, out *url.Values) error"},
		{name: "a heap push", method: "Push(item any)"},
		{name: "a heap push spelled interface{}", method: "Push(item interface{})"},
		{name: "a heap pop", method: "Pop() any"},
		{name: "a flag getter", method: "Get() any"},
		{name: "a boolean flag", method: "IsBoolFlag() bool"},
		{name: "a reader", method: "Read(raw []byte) (int, error)"},
		{name: "a writer", method: "Write(raw []byte) (count int, err error)"},
		{name: "a closer", method: "Close() error"},
		{name: "a seeker", method: "Seek(offset int64, whence int) (int64, error)"},
		{name: "a reader from", method: "ReadFrom(src io.Reader) (int64, error)"},
		{name: "a writer to", method: "WriteTo(out io.Writer) (int64, error)"},
		{name: "a log handler gate", method: "Enabled(ctx context.Context, level slog.Level) bool"},
		{name: "a log handler", method: "Handle(ctx context.Context, record slog.Record) error"},
		{
			name:   "a log handler with attributes",
			method: "WithAttrs(attrs []slog.Attr) slog.Handler",
		},
		{name: "a log handler with a group", method: "WithGroup(name string) slog.Handler"},
		{name: "a round tripper", method: "RoundTrip(req *http.Request) (*http.Response, error)"},
		{name: "a proto message", method: "ProtoMessage()"},
		{name: "a proto reflection", method: "ProtoReflect() protoreflect.Message"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := spots(t, fixture{files: map[string]string{
				"app/a.go": "package app\n\ntype Item struct{}\n\n" +
					"func (item *Item) Add() {}\n\n" +
					"func (item Item) " + testCase.method + " { panic(0) }\n",
			}})
			if !slices.Equal(got, []string(nil)) {
				t.Fatalf("got %q, want none", got)
			}
		})
	}
}
