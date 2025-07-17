package main

import (
    "crypto/sha256"
    "encoding/hex"
    "flag"
    "fmt"
    "log"
    "math/big"

    "github.com/ava-labs/libevm/common"
    "github.com/ava-labs/libevm/core/types"
    "github.com/ava-labs/libevm/crypto"
    "github.com/ava-labs/libevm/rlp"
)

// Hard-coded demo parameters.
const (
    pkHex = "56289e99c94b6912bfc12adc093c9b51124f0dc54ac7a766b2bc5ccf558d8027"
    toHex = "0x48A90C916AD48A72f49FA72A9F889C1BA9Cc9B4b"
    chainID = 1
)

func main() {
	nonceFlag := flag.Uint64("nonce", 0, "nonce to use")
	valueWei := flag.Int64("value", 1, "value in wei")
	toFlag := flag.String("to", toHex, "recipient address")
	dataFlag := flag.String("data", "", "hex-encoded data payload")
	gasPriceGwei := flag.Int64("gasprice", 25, "gas price in Gwei")
	flag.Parse()

	pk, err := crypto.HexToECDSA(pkHex)
	if err != nil {
		log.Fatalf("bad privkey: %v", err)
	}

	to := common.HexToAddress(*toFlag)
	var data []byte
	if *dataFlag != "" {
		data, err = hex.DecodeString(trim0x(*dataFlag))
		if err != nil {
			log.Fatalf("bad data flag: %v", err)
		}
	}

	gasPrice := new(big.Int)
	gasPrice.SetInt64(*gasPriceGwei)
	gasPrice.Mul(gasPrice, big.NewInt(1_000_000_000)) // Convert Gwei to Wei

	tx := types.NewTx(&types.LegacyTx{
		Nonce:    *nonceFlag,
		Gas:      210000,
		GasPrice: gasPrice,
		To:       &to,
		Value:    big.NewInt(*valueWei),
		Data:     data,
	})

	signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(chainID)), pk)
	if err != nil {
		log.Fatalf("sign: %v", err)
	}

	raw, _ := rlp.EncodeToBytes(signed)
	fmt.Printf("0x%s\n", hex.EncodeToString(raw))
	fmt.Fprintf(log.Writer(), "hash=%s sha256=%x\n", signed.Hash(), sha256.Sum256(raw))
}

func trim0x(s string) string {
	if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		return s[2:]
	}
	return s
} 