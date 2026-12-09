package scriptdump

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"
)

var errEncodeBSON = errors.New("cannot encode dump BSON as canonical Extended JSON")
var errKeyOrder = errors.New("dump BSON document field order cannot be preserved in mongosh")

func ejsonExpression(doc any) (string, error) {
	raw, ok := doc.(bson.Raw)
	if !ok {
		encoded, err := bson.Marshal(doc)
		if err != nil {
			return "", errEncodeBSON
		}
		raw = encoded
	}
	value := bson.RawValue{Type: bson.TypeEmbeddedDocument, Value: raw}
	literal, err := inspectBSON(value)
	if err != nil {
		return "", err
	}
	if literal {
		// EJSON treats some literal $ fields as type tags (including $regex in validators).
		// Emit the containers as object/array literals and only EJSON-decode typed leaves.
		var out strings.Builder
		if err := appendBSONLiteral(&out, value); err != nil {
			return "", err
		}
		return out.String(), nil
	}
	canonical, err := bson.MarshalExtJSON(raw, true, false)
	if err != nil || !json.Valid(canonical) {
		return "", errEncodeBSON
	}
	return parseEJSON(string(canonical)), nil
}

func parseEJSON(text string) string {
	return "EJSON.parse(" + jsString(text) + ", { relaxed: false })"
}

func inspectBSON(value bson.RawValue) (literal bool, err error) {
	switch value.Type {
	case bson.TypeEmbeddedDocument:
		fields, err := value.Document().Elements()
		if err != nil {
			return false, errEncodeBSON
		}
		seen := make(map[string]bool, len(fields))
		var nonIndexSeen bool
		var previousIndex uint64
		for i, field := range fields {
			key := field.Key()
			if seen[key] || key == "_bsontype" || !utf8.ValidString(key) {
				return false, errors.New("dump BSON contains a field that cannot be represented safely in mongosh")
			}
			seen[key] = true
			// JavaScript enumerates array-index properties first, in numeric order.
			index, err := strconv.ParseUint(key, 10, 32)
			if err == nil && index < 1<<32-1 && key == strconv.FormatUint(index, 10) {
				if nonIndexSeen || (i > 0 && index <= previousIndex) {
					return false, errKeyOrder
				}
				previousIndex = index
			} else {
				nonIndexSeen = true
			}
			nested, err := inspectBSON(field.Value())
			if err != nil {
				return false, err
			}
			literal = literal || nested || strings.HasPrefix(key, "$") || key == "__proto__"
		}
	case bson.TypeArray:
		items, err := value.Array().Values()
		if err != nil {
			return false, errEncodeBSON
		}
		for _, item := range items {
			nested, err := inspectBSON(item)
			if err != nil {
				return false, err
			}
			literal = literal || nested
		}
	case bson.TypeDateTime:
		const jsDateLimit = 8640000000000000
		if date := value.DateTime(); date < -jsDateLimit || date > jsDateLimit {
			return false, errors.New("dump BSON date is outside the mongosh Date range")
		}
	case bson.TypeString:
		if !utf8.ValidString(value.StringValue()) {
			return false, errEncodeBSON
		}
	case bson.TypeUndefined, bson.TypeDBPointer, bson.TypeCodeWithScope:
		return false, errors.New("dump BSON contains an unsupported legacy BSON type: " + value.Type.String())
	}
	return literal, nil
}

func appendBSONLiteral(out *strings.Builder, value bson.RawValue) error {
	switch value.Type {
	case bson.TypeEmbeddedDocument:
		fields, _ := value.Document().Elements()
		out.WriteByte('{')
		for i, field := range fields {
			if i != 0 {
				out.WriteByte(',')
			}
			out.WriteByte('[')
			out.WriteString(jsString(field.Key()))
			out.WriteString("]:")
			if err := appendBSONLiteral(out, field.Value()); err != nil {
				return err
			}
		}
		out.WriteByte('}')
	case bson.TypeArray:
		items, _ := value.Array().Values()
		out.WriteByte('[')
		for i, item := range items {
			if i != 0 {
				out.WriteByte(',')
			}
			if err := appendBSONLiteral(out, item); err != nil {
				return err
			}
		}
		out.WriteByte(']')
	case bson.TypeString:
		out.WriteString(jsString(value.StringValue()))
	case bson.TypeBoolean, bson.TypeNull:
		out.WriteString(value.String())
	default:
		canonical := value.String()
		if !json.Valid([]byte(canonical)) {
			return errEncodeBSON
		}
		out.WriteString(parseEJSON(canonical))
	}
	return nil
}
