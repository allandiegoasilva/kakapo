package vo

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func GenerateID(prefix string) string {
	const length = 20

	buf := make([]byte, length)

	for i := range buf {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			panic(fmt.Sprintf("failed to generate ID: %v", err))
		}

		buf[i] = alphabet[n.Int64()]
	}

	return prefix + "_" + string(buf)
}
