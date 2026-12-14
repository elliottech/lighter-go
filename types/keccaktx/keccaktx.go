// Package keccaktx computes the Keccak signing hash of a tx: keccak256 over a fixed 264-byte
// serialization of the signed tx fields (33 little-endian u64 lanes, two Keccak-f permutations).
// It is signed by ECDSA-Keccak api keys; Schnorr and personal-sign ECDSA keys sign the Poseidon2
// tx hash, which stays the tx hash of every tx.
//
// The contract is docs/keccak-tx-hash (SPEC.md, layouts.md, layouts.json, vectors.json) on branch
// keccak_gkr_v2 of zklighter-perps-circuits-plonky (layout version 2: only the low 7 bytes of a
// lane hold data, and every tx field is written behind a selector byte, its global field id).
// The layouts, selector ids included, are data: layouts.json is generated from
// testdata/vectors.json (a copy of the contract's vectors.json) with
//
//	go test ./types/keccaktx -run TestLayoutsMatchVectors -update
//
// and checked against testdata/layouts.json (a copy of the contract's layouts.json), so a layout
// or selector change in the contract needs no code change here unless a field is added or renamed.
package keccaktx

import (
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/ethereum/go-ethereum/crypto"
)

const (
	Words         = 33 // lanes in the preimage
	FieldWords    = 29 // lanes 0..28: header and tx fields
	AttrWords     = 4  // lanes 29..32: one attribute each
	PreimageBytes = Words * 8
	HashBytes     = 32

	laneDataBytes  = 7 // the top byte of every lane is zero, so a lane is below the Goldilocks modulus
	maxValueBytes  = 8
	selectorBytes  = 1
	attrValueBytes = 6

	goldilocksModulus = 0xFFFFFFFF00000001

	versionField = "version"
)

// One written piece of a tx field: a selector byte followed by `Width` value bytes, in one lane.
type Part struct {
	Selector uint8 `json:"selector"`
	Width    int   `json:"width"` // bytes, 1..6
}

type Field struct {
	Name  string `json:"name"`
	Width int    `json:"width"` // bytes, 1..8
	// Header fields have no parts and are written as their value. A tx field is written as its
	// parts, low bytes first; a value wider than 6 bytes has two.
	Parts []Part `json:"parts,omitempty"`
}

type TxLayout struct {
	TxType uint8   `json:"tx_type"`
	Name   string  `json:"name"`
	Fields []Field `json:"fields"` // after the header
}

type Layouts struct {
	Version uint8      `json:"version"` // first byte of the preimage
	Header  []Field    `json:"header"`
	Txs     []TxLayout `json:"txs"`
}

type Attribute struct {
	Type  uint8
	Value uint64
}

//go:embed layouts.json
var layoutsJSON []byte

// Where a header field or one part of a tx field is written.
type slot struct {
	name     string
	selector uint8 // 0 for a header field
	width    int   // value bytes
	shift    int   // bits of the field value below this part
	lane     int
	offset   int // byte of the lane the value starts at; the selector is the byte before
}

type txSlots struct {
	fields []Field // header and tx fields
	slots  []slot
}

var (
	layouts Layouts
	slots   = map[uint8]txSlots{}
)

func init() {
	if err := json.Unmarshal(layoutsJSON, &layouts); err != nil {
		panic(fmt.Sprintf("keccaktx: invalid layouts.json: %v", err))
	}
	for _, tx := range layouts.Txs {
		s, err := buildSlots(layouts.Header, tx.Fields)
		if err != nil {
			panic(fmt.Sprintf("keccaktx: invalid layout of tx type %d: %v", tx.TxType, err))
		}
		slots[tx.TxType] = s
	}
}

// Version is the domain/version byte, the first byte of every preimage.
func Version() uint8 {
	return layouts.Version
}

// Packs fields into lanes in order: a header field, or the selector and value of a part of a tx
// field, joins the current lane if it fits in what is left of the lane's 7 data bytes, and starts
// the next lane otherwise. Mirrors `lane_layout` of the circuit and of gen.py.
func buildSlots(header, fields []Field) (txSlots, error) {
	out := txSlots{fields: append(append([]Field(nil), header...), fields...), slots: nil}
	seen := make(map[string]struct{}, len(out.fields))
	lane, used := 0, 0
	place := func(name string, selector uint8, width, shift int) {
		size := width
		if selector != 0 {
			size += selectorBytes
		}
		if used+size > laneDataBytes {
			lane, used = lane+1, 0
		}
		out.slots = append(out.slots, slot{name: name, selector: selector, width: width, shift: shift, lane: lane, offset: used + size - width})
		used += size
	}
	for i, f := range out.fields {
		if f.Width < 1 || f.Width > maxValueBytes {
			return out, fmt.Errorf("field %s has width %d", f.Name, f.Width)
		}
		if _, dup := seen[f.Name]; dup {
			return out, fmt.Errorf("duplicate field %s", f.Name)
		}
		seen[f.Name] = struct{}{}
		if i < len(header) {
			if len(f.Parts) != 0 || f.Width > laneDataBytes {
				return out, fmt.Errorf("header field %s must be one value of at most %d bytes", f.Name, laneDataBytes)
			}
			place(f.Name, 0, f.Width, 0)
			continue
		}
		written := 0
		for _, part := range f.Parts {
			if part.Width < 1 || part.Width > laneDataBytes-selectorBytes {
				return out, fmt.Errorf("field %s has a part of width %d", f.Name, part.Width)
			}
			// Selectors are global field ids: the order slots of grouped orders repeat them.
			if part.Selector == 0 {
				return out, fmt.Errorf("field %s has selector 0, which marks an empty slot", f.Name)
			}
			place(f.Name, part.Selector, part.Width, 8*written)
			written += part.Width
		}
		if written != f.Width {
			return out, fmt.Errorf("the parts of field %s are %d bytes, not %d", f.Name, written, f.Width)
		}
	}
	if lane >= FieldWords {
		return out, fmt.Errorf("fields need %d lanes, at most %d", lane+1, FieldWords)
	}
	return out, nil
}

// HasLayout reports whether the tx type has a Keccak signing hash.
func HasLayout(txType uint8) bool {
	_, ok := slots[txType]
	return ok
}

// FieldNames returns the names of the fields of a tx type, header first, without the version.
func FieldNames(txType uint8) []string {
	names := make([]string, 0, len(slots[txType].fields))
	for _, f := range slots[txType].fields {
		if f.Name != versionField {
			names = append(names, f.Name)
		}
	}
	return names
}

// Lanes builds the 33 preimage lanes. `values` holds every field of the tx type by name (see
// FieldNames); the version is filled in. `attributes` are the non-empty tx attributes.
// A value that does not fit the width of its field is rejected, as the circuit range checks it.
func Lanes(txType uint8, values map[string]uint64, attributes []Attribute) (lanes [Words]uint64, err error) {
	tx, ok := slots[txType]
	if !ok {
		return lanes, fmt.Errorf("keccaktx: tx type %d has no layout", txType)
	}
	if len(values) != len(tx.fields)-1 {
		return lanes, fmt.Errorf("keccaktx: tx type %d takes %d fields, got %d", txType, len(tx.fields)-1, len(values))
	}
	for _, f := range tx.fields {
		if f.Name == versionField {
			continue
		}
		value, ok := values[f.Name]
		if !ok {
			return lanes, fmt.Errorf("keccaktx: tx type %d is missing field %s", txType, f.Name)
		}
		if f.Width == maxValueBytes {
			// the circuit holds the value as one field element
			if value >= goldilocksModulus {
				return lanes, fmt.Errorf("keccaktx: field %s does not fit a field element", f.Name)
			}
		} else if value>>(8*f.Width) != 0 {
			return lanes, fmt.Errorf("keccaktx: field %s does not fit %d bytes", f.Name, f.Width)
		}
	}
	for _, s := range tx.slots {
		value := uint64(layouts.Version)
		if s.name != versionField {
			value = values[s.name]
		}
		part := (value >> s.shift) & (1<<(8*s.width) - 1)
		lanes[s.lane] |= part << (8 * s.offset)
		if s.selector != 0 {
			lanes[s.lane] |= uint64(s.selector) << (8 * (s.offset - selectorBytes))
		}
	}

	if len(attributes) > AttrWords {
		return lanes, fmt.Errorf("keccaktx: %d attributes, at most %d", len(attributes), AttrWords)
	}
	attributes = append([]Attribute(nil), attributes...)
	sort.Slice(attributes, func(i, j int) bool { return attributes[i].Type < attributes[j].Type })
	for i, a := range attributes {
		if a.Type == 0 || (i > 0 && attributes[i-1].Type == a.Type) {
			return lanes, fmt.Errorf("keccaktx: invalid attribute type %d", a.Type)
		}
		if a.Value>>(8*attrValueBytes) != 0 {
			return lanes, fmt.Errorf("keccaktx: attribute %d does not fit %d bytes", a.Type, attrValueBytes)
		}
		lanes[FieldWords+i] = uint64(a.Type) | a.Value<<8
	}
	return lanes, nil
}

// Preimage is the 264 bytes that are hashed: the lanes in little-endian.
func Preimage(lanes [Words]uint64) (preimage [PreimageBytes]byte) {
	for i, lane := range lanes {
		binary.LittleEndian.PutUint64(preimage[8*i:], lane)
	}
	return preimage
}

// Hash is keccak256 of the preimage, the digest an ECDSA-Keccak key signs as is.
func Hash(lanes [Words]uint64) (hash [HashBytes]byte) {
	preimage := Preimage(lanes)
	copy(hash[:], crypto.Keccak256(preimage[:]))
	return hash
}
