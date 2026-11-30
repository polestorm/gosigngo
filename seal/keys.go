package seal

import (
	"crypto"
	"crypto/ed25519"
	"encoding/base64"
	"time"

	"github.com/polestorm/gosigngo/internal/cjson"
)

// PurposeKey is the purpose of the seal by which a key introduces its successor.
const PurposeKey Purpose = "gosigngo.key.v1"

// keysFormat to znacznik formatu rejestru kluczy (ADR 0004).
const keysFormat = "gosigngo-keys/v1"

// Key is an entry of the registry of public keys.
type Key struct {
	// ID is the identifier of the key; it must equal KeyIDOf(PublicKey).
	ID KeyID
	// PublicKey is the Ed25519 public key.
	PublicKey ed25519.PublicKey
	// NotBefore is the start of the period in which the key may seal.
	NotBefore time.Time
	// NotAfter is the end of that period; the zero time means it is open.
	NotAfter time.Time
	// RevokedAt is the time from which seals of the key are no longer trusted; the zero time means the key is
	// not revoked. After a compromise, set it to the time of the compromise, not of its discovery.
	RevokedAt time.Time
	// RevocationReason says why the key was revoked.
	RevocationReason string
	// Previous is the key that introduced this one. The first key of an installation (the root key) introduces
	// itself: its Previous is its own ID.
	Previous KeyID
	// Introduction is the seal value of Previous over this entry (see Introduce).
	Introduction []byte
}

// Registry finds keys by identifier. The caller stores the keys; [Keys] is an implementation in memory.
type Registry interface {
	// Key returns the entry with this identifier.
	Key(id KeyID) (Key, bool)
}

// Keys is a registry held in memory.
type Keys []Key

// Key returns the entry with this identifier.
func (k Keys) Key(id KeyID) (Key, bool) {
	for _, key := range k {
		if key.ID == id {
			return key, true
		}
	}
	return Key{}, false
}

// NewKey returns the registry entry of a public key valid from notBefore, with the identifier filled in. Times
// in the registry have millisecond precision. The entry is not yet introduced: pass it to [Introduce] before it
// goes into a stored registry.
func NewKey(public ed25519.PublicKey, notBefore time.Time) Key {
	return Key{ID: KeyIDOf(public), PublicKey: public, NotBefore: notBefore.UTC().Truncate(time.Millisecond)}
}

// introductionPayload to bajty, które poprzedni klucz pieczętuje, wprowadzając następny: identyfikator, klucz
// publiczny, początek ważności i poprzednik. Koniec ważności i wycofanie do nich nie należą, bo zmieniają się
// później.
func introductionPayload(k Key) ([]byte, error) {
	var b cjson.Builder
	b.String("id", string(k.ID))
	b.String("not_before", formatTime(k.NotBefore))
	b.String("previous", string(k.Previous))
	b.String("public_key", base64.StdEncoding.EncodeToString(k.PublicKey))
	return b.Bytes()
}

// Introduce returns key with Previous and Introduction set: the key behind previous seals the identifier, the
// public key and the start of validity of the new key. The previous key must be valid at key.NotBefore for the
// chain to verify. The first key of an installation (the root key) is introduced by itself: pass its own signer
// as previous. Only the root key may do that.
func Introduce(previous crypto.Signer, key Key) (Key, error) {
	if err := key.check(key.ID); err != nil {
		return Key{}, err
	}
	public, ok := previous.Public().(ed25519.PublicKey)
	if !ok || len(public) != ed25519.PublicKeySize {
		return Key{}, fail(CodeUnsupportedKey, "the signer does not hold an Ed25519 key")
	}
	key.Previous = KeyIDOf(public)
	payload, err := introductionPayload(key)
	if err != nil {
		return Key{}, &Error{Code: CodeInvalidFormat, Message: "the key cannot be written as JSON", Err: err}
	}
	s, err := Sign(previous, PurposeKey, payload)
	if err != nil {
		return Key{}, err
	}
	key.Introduction = s.Value
	return key, nil
}

// VerifyChain checks that the registry is one chain from the root key: every entry holds the public key of its
// identifier, identifiers are unique, the root key is introduced by its own seal and no other key is, and every
// other key is introduced by a seal of its predecessor that was valid at the start of validity of the new key. The caller keeps the identifier of
// the root key outside the registry. A failure gives [CodeKeyChainBroken], [CodeKeyMismatch] or
// [CodeUnsupportedKey].
func (k Keys) VerifyChain(root KeyID) error {
	byID := map[KeyID]Key{}
	for _, key := range k {
		if err := key.check(key.ID); err != nil {
			return err
		}
		if _, dup := byID[key.ID]; dup {
			return fail(CodeKeyChainBroken, "key "+shortID(key.ID)+" is in the registry twice")
		}
		byID[key.ID] = key
	}
	rootKey, ok := byID[root]
	if !ok {
		return fail(CodeKeyChainBroken, "the root key "+shortID(root)+" is not in the registry")
	}
	if rootKey.Previous != root {
		return fail(CodeKeyChainBroken, "the root key is not introduced by itself")
	}
	if err := k.verifyIntroduction(rootKey); err != nil {
		return err
	}
	linked := map[KeyID]bool{root: true} // klucze, od których droga do korzenia jest już sprawdzona
	for _, key := range k {
		var path []KeyID
		for cur := key; !linked[cur.ID]; {
			if len(path) > len(k) {
				return fail(CodeKeyChainBroken, "the predecessors of key "+shortID(key.ID)+" form a cycle")
			}
			previous, ok := byID[cur.Previous]
			if cur.Previous == "" || !ok {
				return fail(CodeKeyChainBroken, "key "+shortID(cur.ID)+" has no predecessor in the registry")
			}
			if cur.Previous == cur.ID {
				return fail(CodeKeyChainBroken, "key "+shortID(cur.ID)+" introduces itself and is not the root key")
			}
			if err := k.verifyIntroduction(cur); err != nil {
				return err
			}
			path = append(path, cur.ID)
			cur = previous
		}
		for _, id := range path {
			linked[id] = true
		}
	}
	return nil
}

// verifyIntroduction sprawdza pieczęć wprowadzającą wpisu: pieczęć klucza Previous nad ładunkiem wprowadzenia,
// oceniana na początek ważności wpisu. Dla korzenia Previous to on sam.
func (k Keys) verifyIntroduction(key Key) error {
	payload, err := introductionPayload(key)
	if err != nil {
		return &Error{Code: CodeInvalidFormat, Message: "the key cannot be written as JSON", Err: err}
	}
	intro := Seal{Algorithm: Ed25519, KeyID: key.Previous, Value: key.Introduction}
	if err := Verify(k, PurposeKey, payload, intro, key.NotBefore); err != nil {
		return &Error{Code: CodeKeyChainBroken, Message: "key " + shortID(key.ID) + " is not introduced by a valid seal of key " + shortID(key.Previous), Err: err}
	}
	return nil
}

// MarshalKeys returns the registry as canonical JSON, for export and for the copy kept outside the database:
// {"format":"gosigngo-keys/v1","keys":[…]}, the keys in the order given. Every entry must be introduced (see
// [Introduce]); an entry without Previous and Introduction gives [CodeInvalidFormat].
func MarshalKeys(keys Keys) ([]byte, error) {
	var items [][]byte
	for _, k := range keys {
		if k.Previous == "" || len(k.Introduction) == 0 {
			return nil, fail(CodeInvalidFormat, "key "+shortID(k.ID)+" is not introduced; the root key introduces itself")
		}
		var b cjson.Builder
		b.String("id", string(k.ID))
		b.String("public_key", base64.StdEncoding.EncodeToString(k.PublicKey))
		b.String("not_before", formatTime(k.NotBefore))
		if !k.NotAfter.IsZero() {
			b.String("not_after", formatTime(k.NotAfter))
		}
		if !k.RevokedAt.IsZero() {
			b.String("revoked_at", formatTime(k.RevokedAt))
			b.String("revocation_reason", k.RevocationReason)
		}
		b.String("previous", string(k.Previous))
		b.String("introduction", base64.StdEncoding.EncodeToString(k.Introduction))
		item, err := b.Bytes()
		if err != nil {
			return nil, &Error{Code: CodeInvalidFormat, Message: "key " + shortID(k.ID) + " cannot be written as JSON", Err: err}
		}
		items = append(items, item)
	}
	var b cjson.Builder
	b.String("format", keysFormat)
	b.Raw("keys", cjson.List(items))
	out, err := b.Bytes()
	if err != nil {
		return nil, &Error{Code: CodeInvalidFormat, Message: "the registry cannot be written as JSON", Err: err}
	}
	return out, nil
}

// ParseKeys reads a registry written by [MarshalKeys]. It checks the format, not the chain: call
// [Keys.VerifyChain] on the result. Anything outside the format gives [CodeInvalidFormat].
func ParseKeys(data []byte) (Keys, error) {
	bad := func(message string) (Keys, error) { return nil, fail(CodeInvalidFormat, message) }
	v, _, err := cjson.Parse(data)
	if err != nil {
		return nil, &Error{Code: CodeInvalidFormat, Message: "the registry is not valid JSON", Err: err}
	}
	format, ok1 := v.Get("format")
	list, ok2 := v.Get("keys")
	if v.Kind != cjson.Object || len(v.Members) != 2 || !ok1 || !ok2 || format.Kind != cjson.String || list.Kind != cjson.Array {
		return bad("a registry has exactly the members format and keys")
	}
	if format.Text != keysFormat {
		return bad("unknown registry format " + format.Text)
	}
	keys := Keys{}
	for _, item := range list.Items {
		f, ok := stringFields(item, []string{"id", "public_key", "not_before", "previous", "introduction"},
			[]string{"not_after", "revoked_at", "revocation_reason"})
		if !ok {
			return bad("a key has members outside the format, or lacks id, public_key, not_before, previous or introduction")
		}
		k := Key{ID: KeyID(f["id"]), Previous: KeyID(f["previous"]), RevocationReason: f["revocation_reason"]}
		if k.PublicKey, err = base64.StdEncoding.Strict().DecodeString(f["public_key"]); err != nil || len(k.PublicKey) != ed25519.PublicKeySize {
			return bad("public_key is not a base64 Ed25519 public key")
		}
		if k.NotBefore, ok = parseTime(f["not_before"]); !ok {
			return bad("not_before is not a UTC time with milliseconds")
		}
		if s, has := f["not_after"]; has {
			if k.NotAfter, ok = parseTime(s); !ok {
				return bad("not_after is not a UTC time with milliseconds")
			}
		}
		_, hasReason := f["revocation_reason"]
		if s, has := f["revoked_at"]; has != hasReason {
			return bad("revoked_at and revocation_reason come together")
		} else if has {
			if k.RevokedAt, ok = parseTime(s); !ok {
				return bad("revoked_at is not a UTC time with milliseconds")
			}
		}
		if k.Previous == "" {
			return bad("previous is empty; the root key names itself")
		}
		if k.Introduction, err = base64.StdEncoding.Strict().DecodeString(f["introduction"]); err != nil || len(k.Introduction) != ed25519.SignatureSize {
			return bad("introduction is not a base64 Ed25519 signature")
		}
		keys = append(keys, k)
	}
	return keys, nil
}
