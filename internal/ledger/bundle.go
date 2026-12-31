// Package ledger rehearses promotion checks on fixed local fixtures.
// Its public key is bundled with the exercise and is not a trust anchor.
package ledger

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
)

var invalid = errors.New("invalid rehearsal evidence")

type envelope struct {
	Payload   json.RawMessage `json:"payload"`
	Signature []byte          `json:"signature"`
}

// Only fixed, non-floating-point structs and string maps are encoded.
func encode(v any) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		panic("invalid internal fixture type")
	}
	return data
}

func digest(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func seal(key ed25519.PrivateKey, v any) []byte {
	payload := encode(v)
	return encode(envelope{payload, ed25519.Sign(key, payload)})
}

// Require byte equality to the independently constructed fixture, even if
// extra fields, duplicate keys or altered casing have a valid signature.
func valid(key ed25519.PublicKey, data []byte, want any) bool {
	var e envelope
	return json.Unmarshal(data, &e) == nil && bytes.Equal(e.Payload, encode(want)) &&
		bytes.Equal(data, encode(e)) && ed25519.Verify(key, e.Payload, e.Signature)
}

type bundle struct {
	root    *os.Root
	public  ed25519.PublicKey
	signing ed25519.PrivateKey // nil on replay
	hashes  map[string]string
}

// Rehearse creates a fresh local exercise. Existing directories are refused.
func Rehearse(dir string) error {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		return invalid
	}
	defer clear(key)
	if os.Mkdir(dir, 0700) != nil {
		return invalid
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return invalid
	}
	defer root.Close()
	b := bundle{root, pub, key, make(map[string]string)}
	if err = b.publish("public.json", encode(pub)); err != nil {
		return err
	}
	if err = b.run(); err != nil {
		return err
	}
	return Verify(dir)
}

// Verify checks completeness, signatures, artifact identity, transitions and
// rendered output. A complete replacement of this self-contained exercise
// with another valid exercise cannot be detected without an external anchor.
func Verify(dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return invalid
	}
	defer root.Close()
	b := bundle{root: root, hashes: make(map[string]string)}
	data := b.load("public.json")
	if json.Unmarshal(data, &b.public) != nil || len(b.public) != ed25519.PublicKeySize || !bytes.Equal(data, encode(b.public)) {
		return invalid
	}
	b.hashes["public.json"] = digest(data)
	if err = b.run(); err != nil {
		return err
	}
	f, err := root.Open(".")
	if err != nil {
		return invalid
	}
	defer f.Close()
	entries, err := f.ReadDir(len(b.hashes) + 1)
	if (err != nil && err != io.EOF) || len(entries) != len(b.hashes) {
		return invalid
	}
	for _, entry := range entries {
		if _, ok := b.hashes[entry.Name()]; !ok {
			return invalid
		}
	}
	return nil
}

func (b *bundle) load(name string) []byte {
	info, err := b.root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil
	}
	f, err := b.root.Open(name)
	if err != nil {
		return nil
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1<<20))
	if err != nil {
		return nil
	}
	return data
}

func (b *bundle) publish(name string, data []byte) error {
	if b.signing == nil {
		if !bytes.Equal(b.load(name), data) {
			return invalid
		}
	} else {
		f, err := b.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return invalid
		}
		if _, err = f.Write(data); err == nil {
			err = f.Sync()
		}
		if f.Close() != nil || err != nil {
			return invalid
		}
	}
	b.hashes[name] = digest(data)
	return nil
}

func (b *bundle) signed(name string, v any) error {
	if b.signing != nil {
		return b.publish(name, seal(b.signing, v))
	}
	data := b.load(name)
	if !valid(b.public, data, v) {
		return invalid
	}
	b.hashes[name] = digest(data)
	return nil
}

type manifest struct {
	Repository string `json:"repository"`
	Workflow   string `json:"workflow"`
	Ref        string `json:"ref"`
	Commit     string `json:"commit"`
	Version    string `json:"version"`
	Digest     string `json:"sha256"`
	SBOM       string `json:"sbom_sha256"`
	Provenance string `json:"provenance_sha256"`
}

func artifact(version string) []byte {
	return []byte("Synthetic MemoSatchel rehearsal " + version + "\n")
}

func inventory(version string) []byte {
	return encode(map[string]string{"name": "synthetic-memosatchel", "version": version, "sha256": digest(artifact(version))})
}

func provenance(version string) []byte {
	return encode(map[string]string{"builder": "synthetic", "commit": commits[version], "sha256": digest(artifact(version))})
}

// Historical source anchors only. Neither revision published these artifacts.
var commits = map[string]string{
	"v1": "f9980cb6f536b8393febb9103fd386807ce6fef4c28a035df7d5471a86df871d",
	"v2": "60a38e1242938b9b2dbca256bbf15276d2c6ee384c6ba52fec14974d542f4c5c",
}

func build(version string) manifest {
	return manifest{"ronli-io/memosatchel", ".github/workflows/checks.yml", "refs/heads/main", commits[version], version,
		digest(artifact(version)), digest(inventory(version)), digest(provenance(version))}
}

func approved(key ed25519.PublicKey, data []byte, expected manifest, payload []byte) bool {
	return len(expected.Commit) == 64 && valid(key, data, expected) && digest(payload) == expected.Digest
}

func (b *bundle) run() error {
	for _, v := range []string{"v1", "v2"} {
		for suffix, data := range map[string][]byte{".artifact": artifact(v), ".sbom.json": inventory(v), ".provenance.json": provenance(v)} {
			if err := b.publish(v+suffix, data); err != nil {
				return err
			}
		}
		if err := b.signed(v+".manifest.json", build(v)); err != nil {
			return err
		}
	}
	events, err := b.exercise()
	if err != nil {
		return err
	}
	page, err := render(events)
	if err != nil {
		return err
	}
	if err = b.publish("index.html", page); err != nil {
		return err
	}
	return b.signed("checkpoint.json", b.hashes)
}
