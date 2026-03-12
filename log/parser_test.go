package log_test

import (
	"bytes"
	"github.com/rettenwander/loghub/log"
	"testing"
)

func TestParse(t *testing.T) {
	data := bytes.NewBuffer([]byte{})
	p := log.NewParser(data)

	tests := []struct {
		data string
		res  log.Log
	}{
		{
			data: "ERROR connecting to database\n",
			res: log.Log{
				Type: "ERROR",
				Msg:  "connecting to database",
			},
		},
		{
			data: "INFO Database healthy\n",
			res: log.Log{
				Type: "INFO",
				Msg:  "Database healthy",
			},
		},
	}

	for _, test := range tests {
		data.Write([]byte(test.data))

		log, err := p.Next()
		if err != nil {
			t.Fatalf("Expected no error: %v", err)
		}

		if log.Type != test.res.Type {
			t.Fatalf("Expected log.Type to be ERROR got: %s", log.Type)
		}

		if log.Msg != test.res.Msg {
			t.Fatalf("Expected log.Msg to be \"connecting to database\" got: %s", log.Msg)
		}
	}
}

func TestParse_NoData(t *testing.T) {
	data := bytes.NewBufferString("")
	p := log.NewParser(data)

	_, err := p.Next()
	if err == nil {
		t.Fatalf("Expected error")
	}
}

func TestParse_OnlyType(t *testing.T) {
	data := bytes.NewBufferString("ERROR\n")
	p := log.NewParser(data)

	_, err := p.Next()
	if err == nil {
		t.Fatalf("Expected error")
	}
}

func TestParse_OnlyTypeEOF(t *testing.T) {
	data := bytes.NewBufferString("INFO")
	p := log.NewParser(data)

	_, err := p.Next()
	if err == nil {
		t.Fatalf("Expected error")
	}
}

func FuzzParse(f *testing.F) {
	f.Add("INFO hello\n")
	f.Add("ERROR connecting to database\n")
	f.Add("WARNING \n")
	f.Add("")
	f.Add("no newline")

	f.Fuzz(func(t *testing.T, input string) {
		data := bytes.NewBufferString(input)
		p := log.NewParser(data)

		// should never panic regardless of input
		p.Next()
	})
}
