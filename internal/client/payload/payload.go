// Package payload encodes and decodes cleartext entry structures before encryption.
package payload

import (
	"encoding/json"
	"fmt"
)

// Credentials holds login/password pair.
type Credentials struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// Text holds arbitrary text data.
type Text struct {
	Data string `json:"data"`
}

// Card holds bank card data.
type Card struct {
	Number string `json:"number"`
	Holder string `json:"holder"`
	Exp    string `json:"exp"`
	CVV    string `json:"cvv"`
}

// Binary holds binary entry metadata in payload.
type Binary struct {
	FileName string `json:"file_name"`
}

func EncodeCredentials(v Credentials) ([]byte, error) {
	return json.Marshal(v)
}

func EncodeText(v Text) ([]byte, error) {
	return json.Marshal(v)
}

func EncodeCard(v Card) ([]byte, error) {
	return json.Marshal(v)
}

func EncodeBinary(v Binary) ([]byte, error) {
	return json.Marshal(v)
}

func DecodeCredentials(data []byte) (Credentials, error) {
	var v Credentials
	if err := json.Unmarshal(data, &v); err != nil {
		return Credentials{}, fmt.Errorf("decode credentials: %w", err)
	}
	return v, nil
}

func DecodeText(data []byte) (Text, error) {
	var v Text
	if err := json.Unmarshal(data, &v); err != nil {
		return Text{}, fmt.Errorf("decode text: %w", err)
	}
	return v, nil
}

func DecodeCard(data []byte) (Card, error) {
	var v Card
	if err := json.Unmarshal(data, &v); err != nil {
		return Card{}, fmt.Errorf("decode card: %w", err)
	}
	return v, nil
}

func DecodeBinary(data []byte) (Binary, error) {
	var v Binary
	if err := json.Unmarshal(data, &v); err != nil {
		return Binary{}, fmt.Errorf("decode binary: %w", err)
	}
	return v, nil
}

func EncodeMetadata(value string) ([]byte, error) {
	if value == "" {
		return nil, nil
	}
	return []byte(value), nil
}
