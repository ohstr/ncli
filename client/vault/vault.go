package vault

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	btcec "github.com/flokiorg/go-flokicoin/crypto"
	"github.com/flokiorg/go-flokicoin/crypto/schnorr"
	"github.com/ohstr/ncli/appdir"
	"github.com/ohstr/ncli/client/prefs"
	"github.com/ohstr/nmilat/nip19"
	"github.com/ohstr/nmilat/nip44"
	"github.com/ohstr/nmilat/nip49"
	"github.com/ohstr/nmilat/utils"
	"sigs.k8s.io/yaml"
)

const vaultFileName = "vault.yaml"

// ErrLabelExists is wrapped into AddEntry's error when label already
// names a saved entry, so a caller can classify it (e.g. as a conflict)
// with errors.Is instead of matching on message text.
var ErrLabelExists = errors.New("vault label already exists")

// ErrKeyExists is wrapped into AddEntry's error when the key is already
// saved, under any label: a key is never stored twice.
var ErrKeyExists = errors.New("key already saved in vault")

// ErrVaultKeyMissing is a vault whose key is gone from prefs.yaml while
// identities saved with it remain: they can't be decrypted, and a new key
// would orphan them, so nothing creates one.
var ErrVaultKeyMissing = errors.New("the vault key is missing from prefs.yaml, so the identities saved with it can't be decrypted; restore prefs.yaml from a backup (a new vault key would orphan them)")

// Entry is one identity saved in the local vault: label and npub are
// plaintext (so listing/inspecting needs no password), but EncryptedNsec is
// a NIP-44 payload only the unlocked vault identity can decrypt.
type Entry struct {
	Label         string `json:"label" yaml:"label"`
	Npub          string `json:"npub" yaml:"npub"`
	EncryptedNsec string `json:"encrypted_nsec" yaml:"encrypted_nsec"`
	CreatedAt     string `json:"created_at" yaml:"created_at"`
}

// vaultFile is the on-disk envelope for vault.yaml.
type vaultFile struct {
	Entries []Entry `json:"entries,omitempty" yaml:"entries,omitempty"`
}

// VaultPath returns the OS-appropriate path to vault.yaml, next to
// prefs.yaml under ncli's shared app config directory.
func Path() string {
	return filepath.Join(appdir.Config(), vaultFileName)
}

// VaultExists reports whether the vault identity has been created yet.
// This is the authoritative check (not vault.yaml's mere presence, which
// mirrors prefs.yaml's "missing file means empty" convention).
func Exists() (bool, error) {
	p, err := prefs.Load()
	if err != nil {
		return false, err
	}
	return p.VaultIdentity != nil, nil
}

// CreateVaultIdentity generates the vault's own keypair, encrypts its
// private key under password (NIP-49), and persists the reference in
// prefs.yaml. It returns the plaintext private key hex too, so callers
// that just created the vault don't need to immediately pay for a second,
// redundant scrypt-based unlock (NIP-49's scrypt is deliberately slow).
func CreateIdentity(password string) (npub, privKeyHex string, err error) {
	p, err := prefs.Load()
	if err != nil {
		return "", "", err
	}
	if p.VaultIdentity != nil {
		return "", "", errors.New("vault identity already exists")
	}
	// Entries already saved are encrypted to the old vault key; a new key
	// would orphan them for good. Refuse instead of doing that silently.
	if entries, err := LoadEntries(); err == nil && len(entries) > 0 {
		return "", "", fmt.Errorf("%w (%d saved, in %s)", ErrVaultKeyMissing, len(entries), Path())
	}

	id, err := GenerateIdentity()
	if err != nil {
		return "", "", fmt.Errorf("failed to generate vault identity: %w", err)
	}

	encryptedNsec, err := nip49.Encrypt(id.PrivKeyHex, password)
	if err != nil {
		return "", "", fmt.Errorf("failed to encrypt vault identity key: %w", err)
	}

	p.VaultIdentity = &prefs.VaultIdentityRef{Npub: id.Npub, EncryptedNsec: encryptedNsec}
	if err := prefs.Save(p); err != nil {
		return "", "", err
	}
	return id.Npub, id.PrivKeyHex, nil
}

// UnlockVaultIdentity decrypts the vault's private key with password.
func Unlock(password string) (string, error) {
	p, err := prefs.Load()
	if err != nil {
		return "", err
	}
	if p.VaultIdentity == nil {
		if entries, err := LoadEntries(); err == nil && len(entries) > 0 {
			return "", fmt.Errorf("%w (%d saved, in %s)", ErrVaultKeyMissing, len(entries), Path())
		}
		return "", errors.New("no vault identity yet; save an identity with `ncli id` to create one")
	}

	privHex, err := nip49.Decrypt(p.VaultIdentity.EncryptedNsec, password) //nolint:staticcheck // also opens vaults saved in the pre-NIP-49 layout
	if err != nil {
		return "", err // "decryption failed (bad password?)" -- already AEAD-authenticated
	}

	// NIP-49's AEAD tag already rules out a wrong password producing this
	// plaintext; this check instead guards against prefs.yaml having been
	// hand-edited/corrupted into a (npub, encrypted_nsec) pair that no
	// longer agree with each other.
	pubHex, err := utils.GetPublicKey(privHex)
	if err != nil {
		return "", fmt.Errorf("vault identity corrupted: %w", err)
	}
	npub, err := nip19.EncodePublicKey(pubHex)
	if err != nil {
		return "", err
	}
	if npub != p.VaultIdentity.Npub {
		return "", errors.New("vault identity corrupted: decrypted key does not match stored npub")
	}

	return privHex, nil
}

// LoadVaultEntries reads vault.yaml, returning a nil slice (not an error)
// if it doesn't exist yet.
func LoadEntries() ([]Entry, error) {
	path := Path()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	var vf vaultFile
	if err := yaml.UnmarshalStrict(data, &vf); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", path, err)
	}
	return vf.Entries, nil
}

// SaveVaultEntries writes entries to vault.yaml, creating its parent
// directory if needed.
func SaveEntries(entries []Entry) error {
	path := Path()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(&vaultFile{Entries: entries})
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// AddEntry encrypts entryPrivKeyHex under a key derived from the
// (already-unlocked) vault private key and that entry's own public key,
// then appends and saves it as a new vault entry. A blank label defaults
// to the entry's own npub (guaranteed unique), so leaving the label prompt
// empty never blocks a save.
func AddEntry(vaultPrivKeyHex, label, entryPrivKeyHex string) (*Entry, error) {
	entryPubHex, err := utils.GetPublicKey(entryPrivKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid identity private key: %w", err)
	}
	npub, err := nip19.EncodePublicKey(entryPubHex)
	if err != nil {
		return nil, err
	}

	label = strings.TrimSpace(label)
	if label == "" {
		label = npub
	}

	entries, err := LoadEntries()
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.Npub == npub {
			return nil, fmt.Errorf("key already saved as %q: %w", e.Label, ErrKeyExists)
		}
		if strings.EqualFold(e.Label, label) {
			return nil, fmt.Errorf("label %q already exists in vault: %w", label, ErrLabelExists)
		}
	}

	convKey, err := deriveEntryConversationKey(vaultPrivKeyHex, npub)
	if err != nil {
		return nil, err
	}
	encryptedNsec, err := nip44.Encrypt(entryPrivKeyHex, convKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt identity key: %w", err)
	}

	entry := Entry{
		Label:         label,
		Npub:          npub,
		EncryptedNsec: encryptedNsec,
		CreatedAt:     time.Now().UTC().Format(time.RFC3339),
	}
	entries = append(entries, entry)
	if err := SaveEntries(entries); err != nil {
		return nil, err
	}
	return &entry, nil
}

// RelabelEntry renames the entry holding npub. A blank label defaults to
// the npub, as in AddEntry.
func RelabelEntry(npub, label string) (*Entry, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		label = npub
	}

	entries, err := LoadEntries()
	if err != nil {
		return nil, err
	}
	idx := -1
	for i, e := range entries {
		if e.Npub == npub {
			idx = i
		} else if strings.EqualFold(e.Label, label) {
			return nil, fmt.Errorf("label %q already exists in vault: %w", label, ErrLabelExists)
		}
	}
	if idx < 0 {
		return nil, fmt.Errorf("%s not saved in vault", npub)
	}

	entries[idx].Label = label
	if err := SaveEntries(entries); err != nil {
		return nil, err
	}
	return &entries[idx], nil
}

// RemoveEntry deletes the entry holding npub and returns it.
func RemoveEntry(npub string) (*Entry, error) {
	entries, err := LoadEntries()
	if err != nil {
		return nil, err
	}
	for i, e := range entries {
		if e.Npub == npub {
			if err := SaveEntries(append(entries[:i:i], entries[i+1:]...)); err != nil {
				return nil, err
			}
			return &e, nil
		}
	}
	return nil, fmt.Errorf("%s not saved in vault", npub)
}

// DecryptEntry reverses AddEntry, given the already-unlocked
// vault private key.
func DecryptEntry(vaultPrivKeyHex string, entry Entry) (string, error) {
	convKey, err := deriveEntryConversationKey(vaultPrivKeyHex, entry.Npub)
	if err != nil {
		return "", err
	}
	return nip44.Decrypt(entry.EncryptedNsec, convKey)
}

// FindEntry looks up a vault entry by exact label (case-insensitive)
// first, then by npub or hex pubkey.
func FindEntry(labelOrNpub string) (*Entry, bool, error) {
	trimmed := strings.TrimSpace(labelOrNpub)
	if trimmed == "" {
		return nil, false, nil
	}

	entries, err := LoadEntries()
	if err != nil {
		return nil, false, err
	}

	for i := range entries {
		if strings.EqualFold(entries[i].Label, trimmed) {
			return &entries[i], true, nil
		}
	}

	targetHex := strings.ToLower(nip19.NormalizeToHex(trimmed))
	for i := range entries {
		entryHex, err := nip19.DecodePublicKey(entries[i].Npub)
		if err != nil {
			continue // corrupt entry -- skip rather than fail the whole lookup
		}
		if strings.EqualFold(entryHex, targetHex) {
			return &entries[i], true, nil
		}
	}

	return nil, false, nil
}

// deriveEntryConversationKey computes the NIP-44 conversation key shared by
// the vault's private key and an entry's own public key. ECDH is
// symmetric, so this is called identically at encrypt time (AddEntry)
// and decrypt time (DecryptEntry).
func deriveEntryConversationKey(vaultPrivKeyHex, entryNpub string) ([]byte, error) {
	privBytes, err := hex.DecodeString(vaultPrivKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid vault private key: %w", err)
	}
	privKey, _ := btcec.PrivKeyFromBytes(privBytes)

	entryPubHex, err := nip19.DecodePublicKey(entryNpub)
	if err != nil {
		return nil, fmt.Errorf("invalid entry npub: %w", err)
	}
	pubBytes, err := hex.DecodeString(entryPubHex)
	if err != nil {
		return nil, fmt.Errorf("invalid entry pubkey: %w", err)
	}
	pubKey, err := schnorr.ParsePubKey(pubBytes)
	if err != nil {
		return nil, fmt.Errorf("unable to parse entry pubkey: %w", err)
	}

	return nip44.GenerateConversationKey(privKey, pubKey)
}
