// Package keccaktx computes the Keccak tx hash: keccak256 over a fixed 264-byte serialization of
// the signed tx fields (33 little-endian u64 lanes, two Keccak-f permutations). It is signed by
// ECDSA-Keccak api keys; Schnorr and personal-sign ECDSA keys keep the Poseidon2 tx hash.
//
// The contract is docs/keccak-tx-hash (SPEC.md, layouts.md, vectors.json) on branch keccak_gkr of
// zklighter-perps-circuits-plonky. The per-type field layouts are data: layouts.json is generated
// from testdata/vectors.json (a copy of the contract's vectors.json) with
//
//	go test ./common/keccaktx -run TestLayoutsMatchVectors -update
//
// so a layout change in the contract needs no code change here unless a field is added or renamed.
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

	fullLane       = 8
	maxPackedBytes = 7 // packed lanes stay below the Goldilocks modulus
	attrValueBytes = 6

	goldilocksModulus = 0xFFFFFFFF00000001

	versionField = "version"
)

type Field struct {
	Name  string `json:"name"`
	Width int    `json:"width"` // bytes, 1..8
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

type slot struct {
	name   string
	width  int
	lane   int
	offset int // bytes
}

var (
	layouts Layouts
	slots   = map[uint8][]slot{}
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

// Packs fields into lanes in order: a field narrower than 8 bytes joins the current lane while
// the lane stays within 7 bytes, an 8-byte field takes a lane of its own.
// Mirrors `lane_layout` of the circuit and of gen.py.
func buildSlots(header, fields []Field) ([]slot, error) {
	out := make([]slot, 0, len(header)+len(fields))
	seen := make(map[string]struct{}, cap(out))
	lane, used := 0, 0
	for _, group := range [][]Field{header, fields} {
		for _, f := range group {
			if f.Width < 1 || f.Width > fullLane {
				return nil, fmt.Errorf("field %s has width %d", f.Name, f.Width)
			}
			if _, dup := seen[f.Name]; dup {
				return nil, fmt.Errorf("duplicate field %s", f.Name)
			}
			seen[f.Name] = struct{}{}
			limit := maxPackedBytes
			if f.Width == fullLane {
				limit = fullLane
			}
			if used+f.Width > limit {
				lane, used = lane+1, 0
			}
			out = append(out, slot{name: f.Name, width: f.Width, lane: lane, offset: used})
			used += f.Width
		}
	}
	if lane >= FieldWords {
		return nil, fmt.Errorf("fields need %d lanes, at most %d", lane+1, FieldWords)
	}
	return out, nil
}

// HasLayout reports whether the tx type has a Keccak tx hash.
func HasLayout(txType uint8) bool {
	_, ok := slots[txType]
	return ok
}

// FieldNames returns the names of the fields of a tx type, header first, without the version.
func FieldNames(txType uint8) []string {
	names := make([]string, 0, len(slots[txType]))
	for _, s := range slots[txType] {
		if s.name != versionField {
			names = append(names, s.name)
		}
	}
	return names
}

// Lanes builds the 33 preimage lanes. `values` holds every field of the tx type by name (see
// FieldNames); the version is filled in. `attributes` are the non-empty tx attributes.
func Lanes(txType uint8, values map[string]uint64, attributes []Attribute) (lanes [Words]uint64, err error) {
	txSlots, ok := slots[txType]
	if !ok {
		return lanes, fmt.Errorf("keccaktx: tx type %d has no layout", txType)
	}
	if len(values) != len(txSlots)-1 {
		return lanes, fmt.Errorf("keccaktx: tx type %d takes %d fields, got %d", txType, len(txSlots)-1, len(values))
	}
	for _, s := range txSlots {
		value := uint64(layouts.Version)
		if s.name != versionField {
			if value, ok = values[s.name]; !ok {
				return lanes, fmt.Errorf("keccaktx: tx type %d is missing field %s", txType, s.name)
			}
		}
		if s.width == fullLane {
			if value >= goldilocksModulus {
				return lanes, fmt.Errorf("keccaktx: field %s does not fit a field element", s.name)
			}
		} else if value>>(8*s.width) != 0 {
			return lanes, fmt.Errorf("keccaktx: field %s does not fit %d bytes", s.name, s.width)
		}
		lanes[s.lane] |= value << (8 * s.offset)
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
