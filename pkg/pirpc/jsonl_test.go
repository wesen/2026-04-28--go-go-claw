package pirpc

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestReadFrameClassifiesResponse(t *testing.T) {
	r := bufio.NewReader(strings.NewReader(`{"id":"req-1","type":"response","command":"prompt","success":true}` + "\n"))
	f, err := ReadFrame(r)
	if err != nil {
		t.Fatalf("ReadFrame: %v", err)
	}
	if !f.IsResponse() {
		t.Fatalf("expected response, got %q", f.Type)
	}
	if f.ID != "req-1" || f.Command != "prompt" {
		t.Fatalf("unexpected frame: %+v", f)
	}
	if !json.Valid(f.Raw) {
		t.Fatalf("raw frame is not valid json: %s", f.Raw)
	}
}

func TestReadFrameClassifiesEventAndStripsCRLF(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("{\"type\":\"agent_start\"}\r\n"))
	f, err := ReadFrame(r)
	if err != nil {
		t.Fatalf("ReadFrame: %v", err)
	}
	if f.IsResponse() || f.Type != "agent_start" {
		t.Fatalf("unexpected frame: %+v", f)
	}
	if bytes.Contains(f.Raw, []byte("\r")) {
		t.Fatalf("raw frame still contains CR: %q", f.Raw)
	}
}

func TestReadFrameHandlesLongLines(t *testing.T) {
	long := strings.Repeat("x", 256*1024)
	input := `{"type":"message_update","payload":"` + long + `"}` + "\n"
	f, err := ReadFrame(bufio.NewReaderSize(strings.NewReader(input), 16))
	if err != nil {
		t.Fatalf("ReadFrame: %v", err)
	}
	if f.Type != "message_update" {
		t.Fatalf("unexpected type %q", f.Type)
	}
	if len(f.Raw) < 256*1024 {
		t.Fatalf("raw frame too small: %d", len(f.Raw))
	}
}

func TestReadFrameMalformedJSONReturnsProtocolError(t *testing.T) {
	f, err := ReadFrame(bufio.NewReader(strings.NewReader("not-json\n")))
	if err == nil {
		t.Fatalf("expected error")
	}
	if f.Type != "protocol_error" {
		t.Fatalf("expected protocol_error frame, got %+v", f)
	}
	if string(f.Raw) != "not-json" {
		t.Fatalf("unexpected raw: %q", f.Raw)
	}
}

func TestWriteCommand(t *testing.T) {
	var b bytes.Buffer
	if err := WriteCommand(&b, PromptCommand("1", "hello")); err != nil {
		t.Fatal(err)
	}
	got := b.String()
	if !strings.HasSuffix(got, "\n") {
		t.Fatalf("command missing newline: %q", got)
	}
	if !strings.Contains(got, `"type":"prompt"`) || !strings.Contains(got, `"message":"hello"`) {
		t.Fatalf("unexpected command json: %s", got)
	}
}
