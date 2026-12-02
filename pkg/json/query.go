package json

import (
	stdjson "encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"strings"

	"github.com/ohler55/ojg/jp"
)

// ErrJSONPathDocument marks a document that cannot be queried.
var ErrJSONPathDocument = errors.New("JSONPath requires a valid JSON document")

var queryNumberOption = jsonv2.WithUnmarshalers(jsonv2.UnmarshalFromFunc(decodeQueryNumber))

// QueryJSONPath returns the values selected by expression in a valid JSON document.
func QueryJSONPath(source, expression string) ([]any, error) {
	path, err := jp.ParseString(expression)
	if err != nil {
		return nil, err
	}
	document, err := DecodeJSONPathDocument([]byte(source))
	if err != nil {
		return nil, err
	}
	return path.Get(document), nil
}

// DecodeJSONPathDocument decodes a document for repeated OJG queries.
func DecodeJSONPathDocument(source []byte) (any, error) {
	var document any
	if err := jsonv2.Unmarshal(source, &document, queryNumberOption); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrJSONPathDocument, err)
	}
	return document, nil
}

func decodeQueryNumber(decoder *jsontext.Decoder, value *any) error {
	if decoder.PeekKind() != jsontext.KindNumber {
		return errors.ErrUnsupported
	}
	raw, err := decoder.ReadValue()
	if err != nil {
		return err
	}
	number := stdjson.Number(raw)
	// OJG's predicates work with native integers and floats. Keep numbers
	// outside their range as JSON numbers so the preview can still display them.
	if integer, err := number.Int64(); err == nil {
		*value = integer
		return nil
	}
	if strings.ContainsAny(string(number), ".eE") {
		if decimal, err := number.Float64(); err == nil {
			*value = decimal
			return nil
		}
	}
	*value = number
	return nil
}
