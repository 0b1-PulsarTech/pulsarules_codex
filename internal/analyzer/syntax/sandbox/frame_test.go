package sandbox

import (
	"bytes"
	"encoding/gob"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestFrameRoundTrip(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	frames, reader := newFrameWriter(&buf), newFrameReader(&buf)
	want := Request{
		Seq:    3,
		Source: syntax.Source{Path: "a.ts", Content: []byte("let a;"), IsTest: true},
		Local:  []string{"#lib/*"},
	}
	if err := frames.write(want); err != nil {
		t.Fatalf("write: %v", err)
	}
	var got Request
	if err := reader.read(&got); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("read %+v, %v", got, err)
	}
	if err := reader.read(&got); !errors.Is(err, io.EOF) {
		t.Fatalf("drained read: %v", err)
	}
}

func TestFrameKeepsBytes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		text string
	}{
		{name: "non-utf8 path", path: "bad\xffname.ts", text: "let a;"},
		{name: "latin-1 body", path: "a.ts", text: "const caf\xe9 = \"\xff\xfe\";"},
		{name: "nul and bom", path: "a.ts", text: "\x00\xef\xbb\xbf\xc0\x80"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			want := Request{
				Seq:    1,
				Source: syntax.Source{Path: testCase.path, Content: []byte(testCase.text)},
			}
			if err := newFrameWriter(&buf).write(want); err != nil {
				t.Fatalf("write: %v", err)
			}
			var got Request
			if err := newFrameReader(&buf).read(&got); err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("read %+v, %v", got, err)
			}
		})
	}
}

func TestReadFrameFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		input   []byte
		wantErr error
		notEOF  bool
	}{
		{name: "empty", input: nil, wantErr: io.EOF},
		{name: "short header", input: []byte{0, 0}, wantErr: io.ErrUnexpectedEOF},
		{name: "short body", input: []byte{0, 0, 0, 9, '{'}, wantErr: io.ErrUnexpectedEOF},
		{name: "no body", input: []byte{0, 0, 0, 9}, wantErr: io.ErrUnexpectedEOF, notEOF: true},
		{name: "oversize", input: []byte{0xff, 0xff, 0xff, 0xff}, wantErr: errFrameSize},
		{name: "bad gob", input: []byte{0, 0, 0, 2, '{', '{'}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got Request
			err := newFrameReader(bytes.NewReader(testCase.input)).read(&got)
			if err == nil {
				t.Fatal("no error")
			}
			if testCase.wantErr != nil && !errors.Is(err, testCase.wantErr) {
				t.Fatalf("error %v, want %v", err, testCase.wantErr)
			}
			if testCase.notEOF && errors.Is(err, io.EOF) {
				t.Fatalf("truncated frame read as clean end: %v", err)
			}
		})
	}
}

func TestWriteFrameFailures(t *testing.T) {
	t.Parallel()

	huge := Request{Source: syntax.Source{Content: []byte(strings.Repeat("a", maxFrame))}}
	testCases := []struct {
		name    string
		out     io.Writer
		payload any
		wantErr error
	}{
		{name: "closed writer", out: failWriter{}, payload: Request{}, wantErr: io.ErrClosedPipe},
		{name: "unencodable payload", out: io.Discard, payload: make(chan int)},
		{name: "oversize payload", out: io.Discard, payload: huge, wantErr: errFrameSize},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			frames := newFrameWriter(testCase.out)
			err := frames.write(testCase.payload)
			if err == nil || (testCase.wantErr != nil && !errors.Is(err, testCase.wantErr)) {
				t.Fatalf("error %v, want %v", err, testCase.wantErr)
			}
			if again := frames.write(Request{}); !errors.Is(again, err) {
				t.Fatalf("a broken writer was reused: %v, want %v", again, err)
			}
		})
	}
}

func TestFrameWriter_BrokenSendsNothing(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	frames := newFrameWriter(&buf)
	if err := frames.write(make(chan int)); err == nil {
		t.Fatal("unencodable payload accepted")
	}
	if err := frames.write(Request{}); err == nil || buf.Len() != 0 {
		t.Fatalf("a broken writer sent %d bytes, error %v", buf.Len(), err)
	}
}

func TestFrameReader_StaysBrokenAfterError(t *testing.T) {
	t.Parallel()

	var good bytes.Buffer
	if err := newFrameWriter(&good).write(hello{Protocol: protocol}); err != nil {
		t.Fatalf("write: %v", err)
	}
	bad := bytes.NewReader([]byte{0, 0, 0, 2, '{', '{'})
	frames := newFrameReader(io.MultiReader(bad, &good))
	var got hello
	first := frames.read(&got)
	if first == nil {
		t.Fatal("no error")
	}
	if again := frames.read(&got); !errors.Is(again, first) {
		t.Fatalf("a broken reader was reused: %+v, %v", got, again)
	}
}

func TestFrameWriter_SecondFrameIsSmaller(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	frames := newFrameWriter(&buf)
	sizes := make([]int, 0, 2)
	for range 2 {
		before := buf.Len()
		if err := frames.write(reply{Seq: 1, File: syntax.File{Path: "a.ts"}}); err != nil {
			t.Fatalf("write: %v", err)
		}
		sizes = append(sizes, buf.Len()-before)
	}
	if sizes[1] >= sizes[0]/2 {
		t.Fatalf("frame sizes %v: the second repeats the type description", sizes)
	}
}

func TestFrameReader_Sequence(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	frames, reader := newFrameWriter(&buf), newFrameReader(&buf)
	sent := []any{
		&hello{Protocol: protocol},
		&reply{Seq: 1, File: syntax.File{Path: "a.ts"}},
		&reply{Seq: 2, File: syntax.File{Path: "b.ts"}},
		&Request{Seq: 3, Local: []string{"#lib/*"}},
	}
	for _, payload := range sent {
		if err := frames.write(payload); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	for _, want := range sent {
		got := reflect.New(reflect.TypeOf(want).Elem()).Interface()
		if err := reader.read(got); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("read %+v, %v, want %+v", got, err, want)
		}
	}
}

func TestFrame_LeavesNoBufferBehind(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	frames, reader := newFrameWriter(&buf), newFrameReader(&buf)
	large := Request{Source: syntax.Source{Content: []byte(strings.Repeat("a", 1<<20))}}
	if err := frames.write(large); err != nil {
		t.Fatalf("write: %v", err)
	}
	var got Request
	if err := reader.read(&got); err != nil {
		t.Fatalf("read: %v", err)
	}
	if frames.body.Cap() != 0 || reader.body.Size() != 0 {
		t.Fatalf("kept %d written and %d read bytes", frames.body.Cap(), reader.body.Size())
	}
}

func TestGreeting_IsRefusedByTheOlderProtocol(t *testing.T) {
	t.Parallel()

	const older = 2
	var buf bytes.Buffer
	if err := newFrameWriter(&buf).write(hello{Protocol: protocol}); err != nil {
		t.Fatalf("write: %v", err)
	}
	var got hello
	body := bytes.NewReader(buf.Bytes()[headerBytes:])
	if err := gob.NewDecoder(body).Decode(&got); err != nil || got.Protocol == older {
		t.Fatalf("greeting %+v, %v", got, err)
	}
}
