package pq

import (
	"encoding/json"
	"fmt"

	"github.com/ava-labs/libevm/common/hexutil"
)

// PQCode is a 64-byte product quantization code.
type PQCode [64]byte

// MarshalJSON marshals the PQCode to a hex string.
func (c PQCode) MarshalJSON() ([]byte, error) {
	return json.Marshal(hexutil.Encode(c[:]))
}

// UnmarshalJSON unmarshals a hex string to a PQCode.
func (c *PQCode) UnmarshalJSON(input []byte) error {
	var hex string
	if err := json.Unmarshal(input, &hex); err != nil {
		return err
	}
	bytes, err := hexutil.Decode(hex)
	if err != nil {
		return err
	}
	if len(bytes) != 64 {
		return fmt.Errorf("expected 64 bytes, got %d", len(bytes))
	}
	copy(c[:], bytes)
	return nil
} 