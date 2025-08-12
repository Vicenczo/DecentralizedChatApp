package utils

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"

	"github.com/libp2p/go-libp2p/core/crypto"
)

func GenerateDeterministicKey(walletAddress, signature string) (crypto.PrivKey, crypto.PubKey, error) {
	// Combine address and signature
	data := []byte(strings.ToLower(walletAddress + signature))

	// Hash the data
	hash := sha256.Sum256(data)

	// Use the 32-byte hash as entropy
	// LibP2P requires a reader, so we make a custom reader
	entropy := strings.NewReader(string(hash[:]))

	// Generate secp256k1 private key from the deterministic entropy
	priv, pub, err := crypto.GenerateKeyPairWithReader(crypto.Secp256k1, 256, entropy)
	if err != nil {
		return nil, nil, err
	}

	return priv, pub, nil
}

func PubKeyToString(pub crypto.PubKey) (string, error) {
	bytes, err := crypto.MarshalPublicKey(pub)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

func StringToPubKey(s string) (crypto.PubKey, error) {
	bytes, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	return crypto.UnmarshalPublicKey(bytes)
}
