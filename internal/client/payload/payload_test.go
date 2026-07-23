package payload

import (
	"testing"
)

func TestCredentialsRoundtrip(t *testing.T) {
	original := Credentials{Login: "user", Password: "pass"}
	raw, err := EncodeCredentials(original)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := DecodeCredentials(raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decoded != original {
		t.Fatalf("mismatch: %+v vs %+v", decoded, original)
	}
}

func TestTextRoundtrip(t *testing.T) {
	original := Text{Data: "note"}
	raw, err := EncodeText(original)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := DecodeText(raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decoded != original {
		t.Fatalf("mismatch")
	}
}

func TestCardRoundtrip(t *testing.T) {
	original := Card{Number: "4111", Holder: "John", Exp: "12/30", CVV: "123"}
	raw, err := EncodeCard(original)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := DecodeCard(raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decoded != original {
		t.Fatalf("mismatch")
	}
}

func TestBinaryRoundtrip(t *testing.T) {
	original := Binary{FileName: "doc.pdf"}
	raw, err := EncodeBinary(original)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := DecodeBinary(raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decoded != original {
		t.Fatalf("mismatch")
	}
}

func TestEncodeMetadata(t *testing.T) {
	if data, err := EncodeMetadata(""); err != nil || data != nil {
		t.Fatalf("empty metadata should be nil")
	}
	data, err := EncodeMetadata("label")
	if err != nil || string(data) != "label" {
		t.Fatalf("metadata encode failed")
	}
}

func TestDecodeInvalidJSON(t *testing.T) {
	if _, err := DecodeText([]byte("{")); err == nil {
		t.Fatal("expected decode error")
	}
}
