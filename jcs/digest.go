package jcs

import (
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
)

// Algorithm names a digest algorithm. The name is part of stored data and never changes.
type Algorithm string

// The digest algorithms this package provides (FIPS 180-4).
const (
	SHA256 Algorithm = "sha-256"
	SHA384 Algorithm = "sha-384"
	SHA512 Algorithm = "sha-512"
)

// Digest is the digest of a canonical form together with the name of its algorithm.
type Digest struct {
	// Algorithm is the algorithm that produced Sum.
	Algorithm Algorithm
	// Sum is the raw digest.
	Sum []byte
}

// String returns the digest as "algorithm:hex", for example "sha-256:9f86d0…".
func (d Digest) String() string {
	return string(d.Algorithm) + ":" + hex.EncodeToString(d.Sum)
}

// Equal reports whether both digests have the same algorithm and the same sum. The sums are compared in
// constant time.
func (d Digest) Equal(other Digest) bool {
	return d.Algorithm == other.Algorithm && len(d.Sum) > 0 && subtle.ConstantTimeCompare(d.Sum, other.Sum) == 1
}

// Sum returns the digest of data, which the caller has already canonicalized. An algorithm other than SHA256,
// SHA384 and SHA512 gives an error with [CodeUnknownAlgorithm].
func Sum(algorithm Algorithm, data []byte) (Digest, error) {
	switch algorithm {
	case SHA256:
		s := sha256.Sum256(data)
		return Digest{algorithm, s[:]}, nil
	case SHA384:
		s := sha512.Sum384(data)
		return Digest{algorithm, s[:]}, nil
	case SHA512:
		s := sha512.Sum512(data)
		return Digest{algorithm, s[:]}, nil
	}
	return Digest{}, errorAt(CodeUnknownAlgorithm, -1, "unknown digest algorithm")
}

// Digest canonicalizes the JSON text src and returns the digest of its canonical form.
func (o Options) Digest(algorithm Algorithm, src []byte) (Digest, error) {
	if _, err := Sum(algorithm, nil); err != nil {
		return Digest{}, err
	}
	canonical, err := o.Canonicalize(src)
	if err != nil {
		return Digest{}, err
	}
	return Sum(algorithm, canonical)
}
