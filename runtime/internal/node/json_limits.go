package node

import (
	"encoding/json"
	"errors"
	"io"
)

// decodeBoundedJSON accepts exactly one document and checks the entire body.
// The extra byte distinguishes a body at the limit from an oversized body.
func decodeBoundedJSON(body io.Reader, maxBytes int64, out any, strictFields bool) error {
	limited := &io.LimitedReader{R: body, N: maxBytes + 1}
	decoder := json.NewDecoder(limited)
	if strictFields {
		decoder.DisallowUnknownFields()
	}
	if err := decoder.Decode(out); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("multiple JSON documents")
		}
		return err
	}
	if limited.N == 0 {
		return errors.New("JSON body exceeds limit")
	}
	return nil
}
