package verify

import (
	"errors"

	"github.com/polestorm/gosigngo/jcs"
	"github.com/polestorm/gosigngo/seal"
	"github.com/polestorm/gosigngo/signature"
)

// Verdict is the result of checking one signature, a chain or the key registry. Verdicts are stable codes.
type Verdict string

// The verdicts of a signature.
const (
	// Valid: the signature is intact and is a signature of this content of this record version.
	Valid Verdict = "valid"
	// ContentChanged: the signature is intact, the content of the record version differs from what was signed.
	ContentChanged Verdict = "content-changed"
	// ContentUnreadable: the content of the record version is not JSON that can be canonicalized.
	ContentUnreadable Verdict = "content-unreadable"
	// WrongRecord: the signature is intact but belongs to another record or another version.
	WrongRecord Verdict = "wrong-record"
	// SealInvalid: a field of the signature, or its seal, was changed after signing.
	SealInvalid Verdict = "seal-invalid"
	// KeyUnknown: the key that sealed the signature is not in the registry.
	KeyUnknown Verdict = "key-unknown"
	// KeyReplaced: the registry entry of the key holds another public key.
	KeyReplaced Verdict = "key-replaced"
	// KeyNotValid: the key was outside its period of validity at the time of the signature.
	KeyNotValid Verdict = "key-not-valid"
	// KeyRevoked: the key had been revoked at the time of the signature.
	KeyRevoked Verdict = "key-revoked"
	// Malformed: the signature has fields outside the format, or its identifier does not fit its content.
	Malformed Verdict = "malformed"
)

// The verdicts of a chain of signatures and of the key registry.
const (
	// ChainValid: the signatures of the record version form one complete chain.
	ChainValid Verdict = "chain-valid"
	// ChainBroken: a signature was removed, replaced, inserted or reordered.
	ChainBroken Verdict = "chain-broken"
	// KeysValid: every key in the registry is introduced by its predecessor, back to the root key.
	KeysValid Verdict = "keys-valid"
	// KeysBroken: the registry is not one chain from the root key.
	KeysBroken Verdict = "keys-broken"
	// KeysNotChecked: no root key was given, so the chain of keys was not checked.
	KeysNotChecked Verdict = "keys-not-checked"
)

// Input is one record version with its signatures.
type Input struct {
	// Record names the record version.
	Record signature.Record
	// Content is the content of the record version as JSON, built by the same rule as when it was signed.
	Content []byte
	// Signatures are the signatures of the record version in the order they were made.
	Signatures []signature.Signature
	// Head is the identifier of the latest signature as the application stored it with the record; empty when
	// it was not stored. With it, a signature removed from the end of the chain is detected.
	Head string
}

// SignatureResult is the verdict on one signature, with what an auditor needs to read it.
type SignatureResult struct {
	// ID is the identifier of the signature.
	ID string
	// Verdict is the result.
	Verdict Verdict
	// Detail is the English message of the check that failed; empty for a valid signature.
	Detail string
	// Signer, Meaning and Time are taken from the signature. They can be trusted only when Verdict is Valid.
	Signer  signature.Signer
	Meaning signature.Meaning
	Time    string
}

// Result is the verdict on one record version.
type Result struct {
	// Record names the record version.
	Record signature.Record
	// Valid is true when every signature is Valid and the chain is ChainValid.
	Valid bool
	// Chain is ChainValid or ChainBroken; ChainDetail says where it broke.
	Chain       Verdict
	ChainDetail string
	// Signatures holds one result per signature, in the order given.
	Signatures []SignatureResult
}

// Record checks the signatures of one record version: each seal against the registry at the time of the
// signature, each signature against the record reference and the digest of the content, and the chain.
func Record(registry seal.Registry, in Input) Result {
	res := Result{Record: in.Record, Chain: ChainValid, Valid: true}
	digests := map[jcs.Algorithm]jcs.Digest{}
	var contentErr error
	for _, s := range in.Signatures {
		r := SignatureResult{ID: s.ID, Verdict: Valid, Signer: s.Signer, Meaning: s.Meaning, Time: s.Time.UTC().Format("2006-01-02T15:04:05.000Z")}
		if err := s.Verify(registry); err != nil {
			r.Verdict, r.Detail = sealVerdict(err), err.Error()
		} else {
			content, ok := digests[s.Content.Algorithm]
			if !ok && contentErr == nil {
				content, contentErr = jcs.Options{MaxSize: -1}.Digest(s.Content.Algorithm, in.Content)
				if contentErr == nil {
					digests[s.Content.Algorithm] = content
				}
			}
			switch err := s.CheckContent(in.Record, content); {
			case s.Record != in.Record:
				r.Verdict, r.Detail = WrongRecord, err.Error()
			case contentErr != nil:
				r.Verdict, r.Detail = ContentUnreadable, contentErr.Error()
			case err != nil:
				r.Verdict, r.Detail = ContentChanged, err.Error()
			}
		}
		if r.Verdict != Valid {
			res.Valid = false
		}
		res.Signatures = append(res.Signatures, r)
	}
	if err := signature.CheckChain(in.Signatures, in.Head); err != nil {
		res.Chain, res.ChainDetail, res.Valid = ChainBroken, err.Error(), false
	}
	return res
}

// sealVerdict zamienia błąd Signature.Verify na werdykt.
func sealVerdict(err error) Verdict {
	var se *seal.Error
	if errors.As(err, &se) {
		switch se.Code {
		case seal.CodeSealInvalid:
			return SealInvalid
		case seal.CodeKeyUnknown:
			return KeyUnknown
		case seal.CodeKeyMismatch, seal.CodeUnsupportedKey:
			return KeyReplaced
		case seal.CodeKeyNotValid:
			return KeyNotValid
		case seal.CodeKeyRevoked:
			return KeyRevoked
		}
	}
	return Malformed
}
