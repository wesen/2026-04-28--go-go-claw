package pirpc

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

const maxFrameBytes = 64 * 1024 * 1024

// ReadFrame reads one pi RPC JSONL frame from r.
//
// Pi's RPC docs are strict about framing: records are separated by LF only,
// with an optional CR before LF. We therefore read until '\n' and trim only
// '\n' and '\r'. We do not use bufio.Scanner because scanner tokens default
// to 64 KiB and RPC frames may contain large messages or tool results.
func ReadFrame(r *bufio.Reader) (Frame, error) {
	line, err := readLine(r)
	if len(line) == 0 && err != nil {
		return Frame{}, err
	}
	line = bytes.TrimSuffix(line, []byte("\n"))
	line = bytes.TrimSuffix(line, []byte("\r"))
	if len(bytes.TrimSpace(line)) == 0 {
		if err != nil {
			return Frame{}, err
		}
		return ReadFrame(r)
	}
	var f Frame
	if unmarshalErr := json.Unmarshal(line, &f); unmarshalErr != nil {
		return Frame{Type: "protocol_error", Raw: append([]byte(nil), line...)}, fmt.Errorf("parse pi rpc frame: %w", unmarshalErr)
	}
	f.Raw = append([]byte(nil), line...)
	if err != nil {
		return f, err
	}
	return f, nil
}

func readLine(r *bufio.Reader) ([]byte, error) {
	var out []byte
	for {
		frag, err := r.ReadBytes('\n')
		out = append(out, frag...)
		if len(out) > maxFrameBytes {
			return out, fmt.Errorf("pi rpc frame exceeds %d bytes", maxFrameBytes)
		}
		if err != bufio.ErrBufferFull {
			if err == io.EOF && len(out) > 0 {
				return out, nil
			}
			return out, err
		}
	}
}

func WriteCommand(w io.Writer, cmd Command) error {
	b, err := json.Marshal(cmd)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	_, err = w.Write(b)
	return err
}
