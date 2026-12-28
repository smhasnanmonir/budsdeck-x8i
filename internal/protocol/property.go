package protocol

import (
	"errors"
	"fmt"
)

// MaxPropertyBatch is the largest number of properties sent in one read.
const MaxPropertyBatch = 7

// PropertyID addresses one entry of the generic settings engine.
type PropertyID struct {
	Service  byte
	Property byte
}

// String formats a property as "service.property", e.g. "4.2".
func (p PropertyID) String() string { return fmt.Sprintf("%d.%d", p.Service, p.Property) }

// PropertyValue is one confirmed property returned by the earbuds.
type PropertyValue struct {
	ID    PropertyID
	Value uint32
}

// BuildPropertyRead builds a property read (01 3A) for 1..MaxPropertyBatch
// properties. Duplicate ids are rejected.
func BuildPropertyRead(ids []PropertyID) (Frame, error) {
	if len(ids) == 0 {
		return Frame{}, errors.New("protocol: property read needs at least one property")
	}
	if len(ids) > MaxPropertyBatch {
		return Frame{}, fmt.Errorf("protocol: property read accepts at most %d properties, got %d", MaxPropertyBatch, len(ids))
	}
	seen := make(map[PropertyID]bool, len(ids))
	var entries []byte
	for _, id := range ids {
		if seen[id] {
			return Frame{}, fmt.Errorf("protocol: duplicate property %s in read", id)
		}
		seen[id] = true
		entry := append(MustTLV(3, U32(uint32(id.Service))), MustTLV(4, U32(uint32(id.Property)))...)
		entry = append(entry, MustTLV(5, nil)...)
		entries = append(entries, MustTLV(2, entry)...)
	}
	return NewFrame(OpPropertyRead, MustTLV(1, entries)), nil
}

// ParsePropertyRead extracts confirmed property values from a 01 3A reply.
func ParsePropertyRead(f Frame) ([]PropertyValue, error) {
	if f.Op() != OpPropertyRead {
		return nil, fmt.Errorf("protocol: property reply has op %s, want %s", OpString(f.Op()), OpString(OpPropertyRead))
	}
	outer, err := DecodeTLVs(f.Payload)
	if err != nil {
		return nil, fmt.Errorf("property read: %w", err)
	}
	if len(outer) != 1 || outer[0].Tag != 1 {
		return nil, fmt.Errorf("property read: expected one tag-1 container, got %d entries", len(outer))
	}
	entries, err := DecodeTLVs(outer[0].Value)
	if err != nil {
		return nil, fmt.Errorf("property read entries: %w", err)
	}
	if len(entries) == 0 {
		return nil, errors.New("property read: reply holds no properties")
	}
	out := make([]PropertyValue, 0, len(entries))
	seen := make(map[PropertyID]bool, len(entries))
	for i, entry := range entries {
		if entry.Tag != 2 {
			return nil, fmt.Errorf("property read: entry %d has tag %d, want 2", i, entry.Tag)
		}
		fields, err := DecodeTLVs(entry.Value)
		if err != nil {
			return nil, fmt.Errorf("property read entry %d: %w", i, err)
		}
		svcRaw, okSvc := FindTLV(fields, 3)
		propRaw, okProp := FindTLV(fields, 4)
		valRaw, okVal := FindTLV(fields, 5)
		if !okSvc || !okProp || !okVal {
			return nil, fmt.Errorf("property read entry %d: missing service, property or value tag", i)
		}
		svc, err := ReadU32(svcRaw)
		if err != nil {
			return nil, fmt.Errorf("property read entry %d service: %w", i, err)
		}
		prop, err := ReadU32(propRaw)
		if err != nil {
			return nil, fmt.Errorf("property read entry %d property: %w", i, err)
		}
		value, err := ReadU32(valRaw)
		if err != nil {
			return nil, fmt.Errorf("property read entry %d value: %w", i, err)
		}
		if svc > 0xFF || prop > 0xFF {
			return nil, fmt.Errorf("property read entry %d: id %d.%d out of range", i, svc, prop)
		}
		id := PropertyID{Service: byte(svc), Property: byte(prop)}
		if seen[id] {
			return nil, fmt.Errorf("property read: duplicate property %s in reply", id)
		}
		seen[id] = true
		out = append(out, PropertyValue{ID: id, Value: value})
	}
	return out, nil
}

// ParsePropertyRequest extracts the requested property ids from a 01 3A
// request. Each entry carries an empty value tag (tag 5 with length 0).
func ParsePropertyRequest(f Frame) ([]PropertyID, error) {
	if f.Op() != OpPropertyRead {
		return nil, fmt.Errorf("protocol: property request has op %s, want %s", OpString(f.Op()), OpString(OpPropertyRead))
	}
	outer, err := DecodeTLVs(f.Payload)
	if err != nil {
		return nil, fmt.Errorf("property request: %w", err)
	}
	if len(outer) != 1 || outer[0].Tag != 1 {
		return nil, fmt.Errorf("property request: expected one tag-1 container, got %d entries", len(outer))
	}
	entries, err := DecodeTLVs(outer[0].Value)
	if err != nil {
		return nil, fmt.Errorf("property request entries: %w", err)
	}
	if len(entries) == 0 || len(entries) > MaxPropertyBatch {
		return nil, fmt.Errorf("property request: %d entries is outside 1..%d", len(entries), MaxPropertyBatch)
	}
	out := make([]PropertyID, 0, len(entries))
	seen := make(map[PropertyID]bool, len(entries))
	for i, entry := range entries {
		if entry.Tag != 2 {
			return nil, fmt.Errorf("property request: entry %d has tag %d, want 2", i, entry.Tag)
		}
		fields, err := DecodeTLVs(entry.Value)
		if err != nil {
			return nil, fmt.Errorf("property request entry %d: %w", i, err)
		}
		svcRaw, okSvc := FindTLV(fields, 3)
		propRaw, okProp := FindTLV(fields, 4)
		valRaw, okVal := FindTLV(fields, 5)
		if !okSvc || !okProp || !okVal {
			return nil, fmt.Errorf("property request entry %d: missing service, property or value tag", i)
		}
		if len(valRaw) != 0 {
			return nil, fmt.Errorf("property request entry %d: value tag must be empty in a request", i)
		}
		svc, err := ReadU32(svcRaw)
		if err != nil {
			return nil, fmt.Errorf("property request entry %d service: %w", i, err)
		}
		prop, err := ReadU32(propRaw)
		if err != nil {
			return nil, fmt.Errorf("property request entry %d property: %w", i, err)
		}
		if svc > 0xFF || prop > 0xFF {
			return nil, fmt.Errorf("property request entry %d: id %d.%d out of range", i, svc, prop)
		}
		id := PropertyID{Service: byte(svc), Property: byte(prop)}
		if seen[id] {
			return nil, fmt.Errorf("property request: duplicate property %s", id)
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, nil
}

// BuildPropertyWrite builds a property write (01 39) with big-endian values.
func BuildPropertyWrite(id PropertyID, value uint32) Frame {
	payload := append(MustTLV(1, U32(uint32(id.Service))), MustTLV(2, U32(uint32(id.Property)))...)
	payload = append(payload, MustTLV(3, U32(value))...)
	return NewFrame(OpPropertyWrite, payload)
}
