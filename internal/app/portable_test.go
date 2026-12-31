package app

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"filippo.io/age"
	"github.com/ronli-io/memosatchel/internal/domain"
)

func localVault(t *testing.T, empty bool) *Vault {
	t.Helper()
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	v := New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	var e error
	if empty {
		e = v.CreateEmpty(key)
	} else {
		e = v.Unlock(key, true)
	}
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(v.Lock)
	return v
}

func TestRecovery(t *testing.T) {
	v := localVault(t, false)
	token, _ := os.ReadFile(filepath.Join(v.dir, "B.token"))
	id, e := v.AddRecord("Inventory", "decision", "transfer", "PrivateCanary", 0)
	if e != nil {
		t.Fatal(e)
	}
	if e = v.Share(id, 1, "B", "warehouse", 0, false); e != nil {
		t.Fatal(e)
	}
	a, _ := os.ReadFile(filepath.Join(v.dir, "A.token"))
	receipt, err := v.Propose(string(a), domain.Proposal{Kind: "decision", Text: "old", IdempotencyKey: "test"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := v.Approve(receipt.ProposalID, "", "", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = v.Correct(second, 1, "updated"); err != nil {
		t.Fatal(err)
	}
	data, e := v.Export()
	if e != nil {
		t.Fatal(e)
	}
	var encrypted, key bytes.Buffer
	if e = v.Backup(&encrypted, &key); e != nil || bytes.Contains(encrypted.Bytes(), []byte("PrivateCanary")) {
		t.Fatal("unsafe backup", e)
	}
	v.Lock()
	for _, tc := range []string{"wrong", "truncated", "valid", "json"} {
		t.Run(tc, func(t *testing.T) {
			dst := localVault(t, true)
			b := encrypted.Bytes()
			k := key.Bytes()
			if tc == "wrong" {
				other, e := age.GenerateX25519Identity()
				if e != nil {
					t.Fatal(e)
				}
				k = []byte(other.String())
			}
			if tc == "truncated" {
				b = b[:len(b)-1]
			}
			var err error
			if tc == "json" {
				err = dst.Import(data)
			} else {
				err = dst.Restore(bytes.NewReader(b), k)
			}
			if tc == "wrong" || tc == "truncated" {
				if err == nil {
					t.Fatal("invalid recovery")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := dst.Export()
			if err != nil || !bytes.Equal(got, data) {
				t.Fatal("roundtrip")
			}
			if _, err = dst.Recall(string(token), domain.Recall{Query: "warehouse"}); err != domain.ErrDenied {
				t.Fatal("old access")
			}
			var n int
			if dst.db.QueryRow("select count(*) from connections").Scan(&n) != nil || n != 0 {
				t.Fatal("active connection")
			}
			if dst.Import(data) == nil {
				t.Fatal("overwrite")
			}
		})
	}
}

func TestNoImportedAuthority(t *testing.T) {
	v := localVault(t, false)
	id, e := v.AddRecord("Personal", "fact", "", "example", 0)
	if e != nil {
		t.Fatal(e)
	}
	data, e := v.Export()
	if e != nil || bytes.Contains(data, []byte(id)) {
		t.Fatal("export contains runtime id")
	}
	for _, bad := range [][]byte{append(data, '0'), bytes.Replace(data, []byte(`"schema_version":1`), []byte(`"schema_version":2`), 1), bytes.Replace(data, []byte(`"kind"`), []byte(`"id":"Hidden","kind"`), 1)} {
		if localVault(t, true).Import(bad) == nil {
			t.Fatal("malformed snapshot accepted")
		}
	}
}
