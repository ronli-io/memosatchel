package app

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
	"github.com/ronli-io/memosatchel/internal/storage"
)

func TestPostingUpgrade(t *testing.T) {
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("permissions")
	}
	key := make([]byte, 32)
	rand.Read(key)
	defer clear(key)
	v := New(dir)
	if err := v.Unlock(key, true); err != nil {
		t.Fatal(err)
	}
	defer v.Lock()
	seedSearch(t, v, "first", "Inventory", "B", "Shared text.", "dispatch", true)
	seedSearch(t, v, "second", "Other", "C", "Separate text.", "dispatch", true)
	if _, e := v.db.Exec(`alter table grants rename to newer;
create table grants(recipient text,id text,rev integer,expires integer,pinned integer,body text not null,labels text not null default '',primary key(recipient,id),foreign key(id,rev) references revisions);
insert into grants select recipient,id,rev,expires,pinned,body,labels from newer;
drop table newer;
delete from ftsB;
insert into ftsB(rowid,id,body,labels) values(90,'first','stale','dispatch');
drop table ftsC;
create table ftsC_data(x);
pragma user_version=7;`); e != nil {
		t.Fatal(e)
	}
	v.Lock()
	path := filepath.Join(dir, "vault.db")
	// The simulated shadow-table collision prevents rebuilding the last index.
	if v.Unlock(key, false) == nil || v.Unlocked() {
		t.Fatal("partial upgrade")
	}
	db, e := storage.Open(path, key, false)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var version, n int
	if db.QueryRow("pragma user_version").Scan(&version) != nil || version != 7 || db.QueryRow("select count(*) from ftsB where rowid=90").Scan(&n) != nil || n != 1 {
		t.Fatal("rollback")
	}
	if _, e = db.Exec("drop table ftsC_data"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	if e = v.Unlock(key, false); e != nil {
		t.Fatal(e)
	}
	if v.db.QueryRow("pragma user_version").Scan(&version) != nil || version != 8 {
		t.Fatal("schema")
	}
	for _, tc := range []struct{ reader, id, text string }{{"B", "first", "Shared text."}, {"C", "second", "Separate text."}} {
		b, e := v.Bind(tc.reader)
		if e != nil {
			t.Fatal(e)
		}
		r, e := v.Recall(b.token, domain.Recall{Query: "dispatch"})
		if e != nil || len(r.Items) != 1 || r.Items[0].ID != tc.id || r.Items[0].Text != tc.text {
			t.Fatal("lost grant")
		}
	}
}

func TestPostingIdentity(t *testing.T) {
	v, b := searchVault(t)
	seedSearch(t, v, "first", "Inventory", "B", "Shared text.", "", false)
	var old int64
	if e := v.db.QueryRow("select rowid from ftsB where id='first'").Scan(&old); e != nil {
		t.Fatal(e)
	}
	if v.Share("first", 1, "B", "Shared text.", 0, false) != nil {
		t.Fatal("replace")
	}
	if _, e := v.db.Exec("insert into ftsB(rowid,id,body,labels) values(?,'first','Shared text.','')", old); e != nil {
		t.Fatal(e)
	}
	r, e := v.Recall(b, domain.Recall{Query: "shared"})
	if e != nil || len(r.Items) != 1 || r.Truncated {
		t.Fatal("stale identical posting was reused")
	}
}

// An integer lookup must never substitute another reader's grant, even if
// every visible field agrees and a misdirected posting survives withdrawal.
func TestPostingWrongReader(t *testing.T) {
	v, b := searchVault(t)
	seedSearch(t, v, "shared", "Inventory", "B", "Same text.", "same", false)
	if v.AddConnection("Reader", "Inventory", "read", 0) != nil || v.ShareLabels("shared", 1, "Reader", "Same text.", 0, false, "same") != nil {
		t.Fatal("second reader")
	}
	for _, want := range []int{1, 0} {
		if want == 0 && v.Unshare("shared", "B") != nil {
			t.Fatal("unshare")
		}
		if _, e := v.db.Exec(`insert into ftsB(rowid,id,body,labels)
 select posting,id,body,labels from grants where recipient='Reader' and id='shared'`); e != nil {
			t.Fatal(e)
		}
		r, e := v.Recall(b, domain.Recall{Query: "same"})
		if e != nil || r.Truncated || len(r.Items) != want {
			t.Fatal("misdirected grant")
		}
	}
}
