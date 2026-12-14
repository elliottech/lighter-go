package keccaktx

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"os"
	"regexp"
	"strconv"
	"testing"
)

var update = flag.Bool("update", false, "regenerate layouts.json from testdata/vectors.json")

type vectorField struct {
	Name  string `json:"name"`
	Width int    `json:"width"`
	Value string `json:"value"`
}

type vector struct {
	Name    string        `json:"name"`
	TxType  uint8         `json:"tx_type"`
	Fields  []vectorField `json:"fields"`
	Written []struct {
		Name     string `json:"name"`
		Selector uint8  `json:"selector"`
		Width    int    `json:"width"`
		Value    string `json:"value"`
		Lane     int    `json:"lane"`
		Offset   int    `json:"offset"`
	} `json:"written"`
	Attributes []struct {
		Type  uint8  `json:"type"`
		Value string `json:"value"`
	} `json:"attributes"`
	Lanes    []string `json:"lanes"`
	Preimage string   `json:"preimage"`
	Hash     string   `json:"tx_hash_keccak"`
}

type vectorFile struct {
	Version uint8    `json:"version"`
	Vectors []vector `json:"vectors"`
}

const headerFields = 7

func loadVectors(t *testing.T) vectorFile {
	raw, err := os.ReadFile("testdata/vectors.json")
	require.NoError(t, err)
	var file vectorFile
	require.NoError(t, json.Unmarshal(raw, &file))
	require.NotEmpty(t, file.Vectors)
	return file
}

func layoutsFromVectors(t *testing.T, file vectorFile) Layouts {
	suffix := regexp.MustCompile(`_\d+$`)
	out := Layouts{Version: file.Version}
	seen := map[uint8]int{}
	for _, v := range file.Vectors {
		// `written` lists the pieces of every field in order: one per header field, and for a tx
		// field one piece per selector, low bytes first.
		fields := make([]Field, len(v.Fields))
		written := v.Written
		for i, f := range v.Fields {
			fields[i] = Field{Name: f.Name, Width: f.Width}
			if i < headerFields {
				require.Equal(t, f.Name, written[0].Name, v.Name)
				require.Zero(t, written[0].Selector, v.Name)
				written = written[1:]
				continue
			}
			for width := 0; width < f.Width; written = written[1:] {
				require.NotEmpty(t, written, v.Name)
				require.Contains(t, written[0].Name, f.Name, v.Name)
				fields[i].Parts = append(fields[i].Parts, Part{Selector: written[0].Selector, Width: written[0].Width})
				width += written[0].Width
			}
		}
		require.Empty(t, written, v.Name)
		require.Greater(t, len(fields), headerFields-1, v.Name)
		if out.Header == nil {
			out.Header = fields[:headerFields]
		}
		require.Equal(t, out.Header, fields[:headerFields], v.Name)
		tx := TxLayout{TxType: v.TxType, Name: suffix.ReplaceAllString(v.Name, ""), Fields: fields[headerFields:]}
		if i, ok := seen[v.TxType]; ok {
			require.Equal(t, out.Txs[i], tx, v.Name)
			continue
		}
		seen[v.TxType] = len(out.Txs)
		out.Txs = append(out.Txs, tx)
	}
	return out
}

func TestLayoutsMatchVectors(t *testing.T) {
	want := layoutsFromVectors(t, loadVectors(t))
	if *update {
		raw, err := json.MarshalIndent(want, "", " ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile("layouts.json", append(raw, '\n'), 0o600))
		return
	}
	require.Equal(t, want, layouts)
}

func TestVectors(t *testing.T) {
	file := loadVectors(t)
	require.Equal(t, file.Version, Version())
	for _, v := range file.Vectors {
		values := map[string]uint64{}
		for _, f := range v.Fields {
			value, err := strconv.ParseUint(f.Value, 10, 64)
			require.NoError(t, err, v.Name)
			if f.Name == versionField {
				require.Equal(t, uint64(Version()), value, v.Name)
				continue
			}
			values[f.Name] = value
		}
		var attributes []Attribute
		for i := len(v.Attributes) - 1; i >= 0; i-- { // any order is accepted
			value, err := strconv.ParseUint(v.Attributes[i].Value, 10, 64)
			require.NoError(t, err, v.Name)
			attributes = append(attributes, Attribute{Type: v.Attributes[i].Type, Value: value})
		}

		lanes, err := Lanes(v.TxType, values, attributes)
		require.NoError(t, err, v.Name)

		// every piece is written where and as the contract says
		txSlots := slots[v.TxType].slots
		require.Len(t, txSlots, len(v.Written), v.Name)
		for i, w := range v.Written {
			s := txSlots[i]
			require.Equal(t, [4]int{int(w.Selector), w.Width, w.Lane, w.Offset}, [4]int{int(s.selector), s.width, s.lane, s.offset}, "%s %s", v.Name, w.Name)
			require.Equal(t, w.Value, strconv.FormatUint(lanes[s.lane]>>(8*s.offset)&(1<<(8*s.width)-1), 10), "%s %s", v.Name, w.Name)
			if s.selector != 0 {
				require.Equal(t, uint64(s.selector), lanes[s.lane]>>(8*(s.offset-1))&0xff, "%s %s", v.Name, w.Name)
			}
		}
		for i, lane := range lanes {
			require.Zero(t, lane>>(8*laneDataBytes), "%s lane %d", v.Name, i)
		}
		require.Len(t, v.Lanes, Words, v.Name)
		for i, want := range v.Lanes {
			require.Equal(t, want, strconv.FormatUint(lanes[i], 10), "%s lane %d", v.Name, i)
		}
		preimage := Preimage(lanes)
		require.Equal(t, v.Preimage, hex.EncodeToString(preimage[:]), v.Name)
		hash := Hash(lanes)
		require.Equal(t, v.Hash, hex.EncodeToString(hash[:]), v.Name)
	}
}

func TestLanesRejectsInvalidInput(t *testing.T) {
	file := loadVectors(t)
	v := file.Vectors[0]
	values := func() map[string]uint64 {
		out := map[string]uint64{}
		for _, f := range v.Fields[1:] {
			out[f.Name], _ = strconv.ParseUint(f.Value, 10, 64)
		}
		return out
	}

	_, err := Lanes(v.TxType, values(), nil)
	require.NoError(t, err)

	_, err = Lanes(0, values(), nil)
	require.Error(t, err)

	missing := values()
	delete(missing, "nonce")
	_, err = Lanes(v.TxType, missing, nil)
	require.Error(t, err)

	wide := values()
	wide["chain_id"] = 1 << 32
	_, err = Lanes(v.TxType, wide, nil)
	require.Error(t, err)

	wideNonce := values()
	wideNonce["nonce"] = 1 << 48
	_, err = Lanes(v.TxType, wideNonce, nil)
	require.Error(t, err)

	// an 8-byte value is one field element of the circuit
	notCanonical := values()
	notCanonical["pub_key_0"] = goldilocksModulus
	_, err = Lanes(v.TxType, notCanonical, nil)
	require.Error(t, err)
	notCanonical["pub_key_0"] = goldilocksModulus - 1
	_, err = Lanes(v.TxType, notCanonical, nil)
	require.NoError(t, err)

	for _, attributes := range [][]Attribute{
		{{Type: 0, Value: 1}},
		{{Type: 1, Value: 1}, {Type: 1, Value: 2}},
		{{Type: 1, Value: 1 << 48}},
		{{Type: 1}, {Type: 2}, {Type: 3}, {Type: 4}, {Type: 5}},
	} {
		_, err = Lanes(v.TxType, values(), attributes)
		require.Error(t, err)
	}
}
