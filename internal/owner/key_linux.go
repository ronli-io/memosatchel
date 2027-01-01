//go:build linux && cgo && libsecret

package owner

/*
#cgo pkg-config: libsecret-1
#include <libsecret/secret.h>
#include <stdlib.h>
#include <string.h>

static const SecretSchema vault_schema = {
    .name = "com.memosatchel.vault.v1",
    .flags = SECRET_SCHEMA_NONE,
    .attributes = {{"account", SECRET_SCHEMA_ATTRIBUTE_STRING}, {NULL, 0}}
};

enum { VAULT_ADD, VAULT_READ, VAULT_DELETE };

// Use a fresh proxy so a previous operation cannot supply a cached secret or
// stale lock state. Never search the session collection or request an unlock.
static int vault_key(int op, const char *id, char *key, size_t size, GCancellable *cancel) {
    SecretService *service = secret_service_open_sync(SECRET_TYPE_SERVICE,
        "org.freedesktop.secrets", SECRET_SERVICE_OPEN_SESSION | SECRET_SERVICE_LOAD_COLLECTIONS,
        cancel, NULL);
    if (!service) return 0;

    int ok = 0;
    GList *collections = NULL, *items = NULL;
    SecretCollection *login = NULL;
    GHashTable *attrs = NULL;
    SecretValue *value = NULL;
    GError *error = NULL;
    if (g_strcmp0(secret_service_get_session_algorithms(service),
                  "dh-ietf1024-sha256-aes128-cbc-pkcs7") != 0) goto out;

    collections = secret_service_get_collections(service);
    for (GList *it = collections; it; it = it->next) {
        const char *path = g_dbus_proxy_get_object_path(G_DBUS_PROXY(it->data));
        if (g_str_equal(path, "/org/freedesktop/secrets/collection/login"))
            login = it->data;
    }
    if (!login || secret_collection_get_locked(login)) goto out;

    attrs = secret_attributes_build(&vault_schema, "account", id, NULL);
    if (!attrs) goto out;
    items = secret_collection_search_sync(login, &vault_schema, attrs,
                                          SECRET_SEARCH_ALL, cancel, &error);
    if (error) goto out;
    if (op == VAULT_ADD) {
        if (items) goto out;
        value = secret_value_new(key, size, "application/octet-stream");
        if (!value) goto out;
        SecretItem *created = secret_item_create_sync(login, &vault_schema, attrs,
            "MemoSatchel vault", value, SECRET_ITEM_CREATE_NONE, cancel, NULL);
        if (created) {
            ok = 1;
            g_object_unref(created);
        }
    } else {
        if (!items || items->next) goto out;
        SecretItem *item = items->data;
        if (secret_item_get_locked(item)) goto out;
        if (op == VAULT_DELETE) {
            ok = secret_item_delete_sync(item, cancel, NULL);
        } else if (op == VAULT_READ && secret_item_load_secret_sync(item, cancel, NULL)) {
            value = secret_item_get_secret(item);
            if (!value) goto out;
            gsize len = 0;
            const char *bytes = secret_value_get(value, &len);
            if (bytes && len == size) {
                memcpy(key, bytes, size);
                ok = 1;
            }
        }
    }
out:
    g_clear_error(&error);
    if (value) secret_value_unref(value);
    if (attrs) g_hash_table_unref(attrs);
    g_list_free_full(items, g_object_unref);
    g_list_free_full(collections, g_object_unref);
    g_object_unref(service);
    return ok;
}
*/
import "C"

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var errKeyStore = errors.New("local secret service unavailable")

func addKey(account string, key []byte) error  { return serviceKey(C.VAULT_ADD, account, key) }
func readKey(account string, key []byte) error { return serviceKey(C.VAULT_READ, account, key) }
func removeKey(account string) error           { return serviceKey(C.VAULT_DELETE, account, nil) }

func serviceKey(op C.int, account string, key []byte) error {
	address := os.Getenv("DBUS_SESSION_BUS_ADDRESS")
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if !strings.HasPrefix(address, "unix:path=/") || strings.Contains(address, ";") || !filepath.IsAbs(dir) {
		return errKeyStore
	}
	// Serialize the search-and-create sequence across cooperating owner
	// processes. This directory stores no key material.
	path := filepath.Join(dir, "memosatchel")
	if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
		return errKeyStore
	}
	fd, err := syscall.Open(path, syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return errKeyStore
	}
	defer syscall.Close(fd)
	var stat syscall.Stat_t
	if syscall.Fstat(fd, &stat) != nil || stat.Uid != uint32(os.Geteuid()) || stat.Mode&0077 != 0 ||
		syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return errKeyStore
	}

	id := C.CString(account)
	defer C.free(unsafe.Pointer(id))
	cancel := C.g_cancellable_new()
	defer C.g_object_unref(C.gpointer(cancel))
	done := make(chan struct{})
	timer := time.AfterFunc(10*time.Second, func() { C.g_cancellable_cancel(cancel); close(done) })
	var data *C.char
	if len(key) > 0 {
		data = (*C.char)(unsafe.Pointer(&key[0]))
	}
	ok := C.vault_key(op, id, data, C.size_t(len(key)), cancel)
	if !timer.Stop() {
		<-done
	}
	if ok == 0 {
		return errKeyStore
	}
	return nil
}
