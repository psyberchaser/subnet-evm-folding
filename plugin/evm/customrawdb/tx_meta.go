package customrawdb

import (
    "math/big"

    "github.com/ava-labs/libevm/common"
    "github.com/ava-labs/libevm/ethdb"
    "github.com/ava-labs/libevm/rlp"
)

// TxMetaPrefix is the key prefix for per-transaction metadata stubs that
// survive block folding. Full key: "meta.tx." || <32-byte txHash>
var (
    TxMetaPrefix = []byte("meta.tx.")
    txMetaKeyLen = len(TxMetaPrefix) + common.HashLength // 8 + 32 = 40
)

// TxMeta is a fixed-contents summary of a transaction – enough for explorers
// to display "from / to / value / gas" after the block body has been pruned.
// It is intentionally small (≈ <100 bytes when RLP-encoded).
//
// All numeric fields mirror the original signed tx values.  GasPrice may be
// nil on typed/EIP-1559 transactions (fee cap & tip live elsewhere) – callers
// should treat a nil pointer as "not applicable".
//
// NOTE: When encoded via RLP, zero-address/zero-value fields take only 1 byte
// each, so the stub is still tiny.
//
//     From      – 20 B (derived from signature)
//     To        – 20 B (0x0 for contract-creation)
//     Value     – big.Int (typically ≤ 32 B)
//     Gas       – uint64 (rlp: variable-length, ≤9 B)
//     GasPrice  – *big.Int
//     MethodID  – first 4 bytes of input data (all zeros if none)
//
// Total encoded size in practice: 70–90 bytes.
type TxMeta struct {
    From     common.Address
    To       common.Address
    Value    *big.Int
    Gas      uint64
    GasPrice *big.Int
    MethodID [4]byte
}

// PutTxMeta RLP-encodes [meta] and stores it under "meta.tx.<hash>".
func PutTxMeta(db ethdb.KeyValueWriter, hash common.Hash, meta TxMeta) error {
    enc, err := rlp.EncodeToBytes(meta)
    if err != nil {
        return err
    }
    key := make([]byte, txMetaKeyLen)
    copy(key, TxMetaPrefix)
    copy(key[len(TxMetaPrefix):], hash.Bytes())
    return db.Put(key, enc)
}

// GetTxMeta loads and RLP-decodes a TxMeta stub. Returns ErrNotFound if the
// key is missing.
func GetTxMeta(db ethdb.KeyValueReader, hash common.Hash) (TxMeta, error) {
    var m TxMeta
    key := make([]byte, txMetaKeyLen)
    copy(key, TxMetaPrefix)
    copy(key[len(TxMetaPrefix):], hash.Bytes())
    b, err := db.Get(key)
    if err != nil {
        return m, err
    }
    if err := rlp.DecodeBytes(b, &m); err != nil {
        return m, err
    }
    return m, nil
} 