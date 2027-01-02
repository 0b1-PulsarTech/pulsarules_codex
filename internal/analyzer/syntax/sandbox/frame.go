package sandbox

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
)

const (
	headerBytes = 4
	maxFrame    = 16 << 20
)

var errFrameSize = errors.New("frame is over the size limit")

type frameWriter struct {
	out     io.Writer
	body    bytes.Buffer
	encoder *gob.Encoder
	failure error
}

type frameReader struct {
	in      io.Reader
	body    bytes.Reader
	decoder *gob.Decoder
	failure error
}

func newFrameWriter(out io.Writer) *frameWriter {
	frames := &frameWriter{out: out}
	// One encoder for the life of the process describes each type once.
	frames.encoder = gob.NewEncoder(&frames.body)
	return frames
}

func newFrameReader(in io.Reader) *frameReader {
	frames := &frameReader{in: in}
	frames.decoder = gob.NewDecoder(&frames.body)
	return frames
}

func (frames *frameWriter) write(payload any) error {
	// The gob state is ahead of the peer after any failure, so the channel stays broken.
	if frames.failure == nil {
		frames.failure = frames.send(payload)
	}
	return frames.failure
}

func (frames *frameWriter) send(payload any) error {
	// A fresh buffer per frame keeps one large message from staying allocated.
	defer func() { frames.body = bytes.Buffer{} }()
	if err := frames.encoder.Encode(payload); err != nil {
		return fmt.Errorf("encode frame: %w", err)
	}
	size := frames.body.Len()
	if size > maxFrame {
		return fmt.Errorf("encode frame: %w", errFrameSize)
	}
	frame := make([]byte, headerBytes, headerBytes+size)
	//nolint:gosec // The size is bounded by maxFrame above.
	binary.BigEndian.PutUint32(frame, uint32(size))
	if _, err := frames.out.Write(append(frame, frames.body.Bytes()...)); err != nil {
		return fmt.Errorf("write frame: %w", err)
	}
	return nil
}

func (frames *frameReader) read(into any) error {
	// After a failure the decoder may lack a type the peer already sent, so the first one is final.
	if frames.failure == nil {
		frames.failure = frames.receive(into)
	}
	return frames.failure
}

func (frames *frameReader) receive(into any) error {
	var header [headerBytes]byte
	if _, err := io.ReadFull(frames.in, header[:]); err != nil {
		return fmt.Errorf("read frame header: %w", err)
	}
	size := binary.BigEndian.Uint32(header[:])
	if size > maxFrame {
		return fmt.Errorf("read frame: %w", errFrameSize)
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(frames.in, body); err != nil {
		return fmt.Errorf("read frame body: %w", noEOF(err))
	}
	frames.body.Reset(body)
	defer frames.body.Reset(nil)
	if err := frames.decoder.Decode(into); err != nil {
		return fmt.Errorf("decode frame: %w", err)
	}
	return nil
}

func noEOF(err error) error {
	if errors.Is(err, io.EOF) {
		return io.ErrUnexpectedEOF
	}
	return err
}
