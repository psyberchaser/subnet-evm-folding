package customrawdb

import (
    "github.com/ava-labs/libevm/common"
    "github.com/ava-labs/libevm/ethdb"
    "github.com/ava-labs/avalanchego/database"
    "github.com/ava-labs/subnet-evm/pq"
)

var (
    // TxPQPrefix is the key prefix for transaction-level PQ codes in the chaindb.
    // Full key layout:  "pq.tx." || <32-byte txHash>
    TxPQPrefix = []byte("pq.tx.")
    txPQKeyLen = len(TxPQPrefix) + common.HashLength // == 6 + 32 = 38
)

// PutTxPQCode stores the 64-byte Product-Quantization code for the given tx hash.
func PutTxPQCode(db ethdb.KeyValueWriter, hash common.Hash, code pq.PQCode) error {
    key := make([]byte, txPQKeyLen)
    copy(key, TxPQPrefix)
    copy(key[len(TxPQPrefix):], hash.Bytes())
    return db.Put(key, code[:])
}

// GetTxPQCode retrieves the PQ code for the tx hash. Returns an error if not found.
func GetTxPQCode(db ethdb.KeyValueReader, hash common.Hash) (pq.PQCode, error) {
    var out pq.PQCode
    key := make([]byte, txPQKeyLen)
    copy(key, TxPQPrefix)
    copy(key[len(TxPQPrefix):], hash.Bytes())
    b, err := db.Get(key)
    if err != nil {
        return out, err
    }
    if len(b) != 64 {
        return out, database.ErrNotFound // malformed entry
    }
    copy(out[:], b)
    return out, nil
}

// AllTxPQCodes scans the DB for every stored tx PQ code and returns a map[txHash]code.
// Intended for PoC linear-scan similarity search; not performance-critical.
func AllTxPQCodes(db ethdb.Iteratee) map[common.Hash]pq.PQCode {
    res := make(map[common.Hash]pq.PQCode)
    it := db.NewIterator(TxPQPrefix, nil)
    defer it.Release()
    for it.Next() {
        key := it.Key()
        if len(key) != txPQKeyLen {
            continue // skip malformed key lengths
        }
        var id common.Hash
        copy(id[:], key[len(TxPQPrefix):])
        if len(it.Value()) != 64 {
            continue // skip malformed values
        }
        var c pq.PQCode
        copy(c[:], it.Value())
        res[id] = c
    }
    return res
} 