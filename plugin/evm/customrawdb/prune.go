package customrawdb

import (
    "github.com/ava-labs/libevm/common"
    "github.com/ava-labs/libevm/core/rawdb"
    "github.com/ava-labs/libevm/core/types"
    "github.com/ava-labs/libevm/ethdb"
)

// PruneBlock removes the bulky components of [block] that are safe to delete
// after folding: the RLP-encoded body and each transaction-lookup entry.
//
//   • Header, receipts, state trie and the PQ / meta buckets are **not** touched.
//   • If a key is already missing this is treated as non-fatal.
//
// Returns the number of individual DB keys deleted.
func PruneBlock(db ethdb.KeyValueWriter, blk *types.Block) int {
    deleted := 0

    // 1. Body (transactions + ommers) – key: "b" || num || hash
    rawdb.DeleteBody(db, blk.Hash(), blk.NumberU64())
    deleted++

    // 2. Tx-lookup entries – key: "l" || txHash
    for _, tx := range blk.Transactions() {
        var key [1 + common.HashLength]byte // 'l' + 32
        key[0] = 'l'
        copy(key[1:], tx.Hash().Bytes())
        _ = db.Delete(key[:])
        deleted++
    }
    return deleted
} 