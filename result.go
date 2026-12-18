package aislecourse

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"unicode/utf8"
)

const MaxResultBytes = 1 << 20

// DecodeResult reads a single bounded plan. Call Verify to check its routes.
func DecodeResult(r io.Reader) (Result, error) {
	body, err := io.ReadAll(io.LimitReader(r, MaxResultBytes+1))
	if err != nil {
		return Result{}, err
	}
	if len(body) > MaxResultBytes || !utf8.Valid(body) {
		return Result{}, errors.New("plan must be UTF-8 JSON of at most 1 MiB")
	}
	tokens := json.NewDecoder(bytes.NewReader(body))
	tokens.UseNumber()
	if err := checkJSON(tokens, 0, "plan"); err != nil {
		return Result{}, err
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.DisallowUnknownFields()
	var result Result
	if err := d.Decode(&result); err != nil {
		return Result{}, err
	}
	if err := d.Decode(new(json.RawMessage)); err != io.EOF {
		return Result{}, errors.New("expected one plan")
	}
	return result, nil
}
