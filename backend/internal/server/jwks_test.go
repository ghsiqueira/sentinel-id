package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
)

func parsePoint(point []byte) (*ecdsa.PublicKey, error) {
	return ecdsa.ParseUncompressedPublicKey(elliptic.P256(), point)
}
