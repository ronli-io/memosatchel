//go:build darwin && cgo

package owner

/*
#cgo LDFLAGS: -framework Security -framework CoreFoundation
#include <Security/Security.h>
#include <stdlib.h>

// Use the local login keychain. Synchronizable items are excluded by default.
static CFMutableDictionaryRef vaultQuery(const char *id) {
	CFMutableDictionaryRef q = CFDictionaryCreateMutable(NULL, 0,
		&kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	CFStringRef account = CFStringCreateWithCString(NULL, id, kCFStringEncodingASCII);
	CFDictionarySetValue(q, kSecClass, kSecClassGenericPassword);
	CFDictionarySetValue(q, kSecAttrService, CFSTR("com.memosatchel.vault.v1"));
	CFDictionarySetValue(q, kSecAttrAccount, account);
	CFRelease(account);
	return q;
}

static OSStatus saveVaultKey(const char *id, const UInt8 *key, CFIndex len) {
	CFMutableDictionaryRef q = vaultQuery(id);
	CFDataRef data = CFDataCreate(NULL, key, len);
	CFDictionarySetValue(q, kSecValueData, data);
	OSStatus status = SecItemAdd(q, NULL);
	CFRelease(data);
	CFRelease(q);
	return status;
}

static OSStatus loadVaultKey(const char *id, UInt8 *key, CFIndex len) {
	CFMutableDictionaryRef q = vaultQuery(id);
	CFDictionarySetValue(q, kSecReturnData, kCFBooleanTrue);
	CFDictionarySetValue(q, kSecMatchLimit, kSecMatchLimitOne);
	CFTypeRef result = NULL;
	OSStatus status = SecItemCopyMatching(q, &result);
	if (status == errSecSuccess) {
		if (result && CFGetTypeID(result) == CFDataGetTypeID() && CFDataGetLength(result) == len) {
			CFDataGetBytes(result, CFRangeMake(0, len), key);
		} else {
			status = errSecDecode;
		}
	}
	if (result) CFRelease(result);
	CFRelease(q);
	return status;
}

static OSStatus deleteVaultKey(const char *id) {
	CFMutableDictionaryRef q = vaultQuery(id);
	OSStatus status = SecItemDelete(q);
	CFRelease(q);
	return status;
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func keyStatus(status C.OSStatus) error {
	if status != C.errSecSuccess {
		return fmt.Errorf("Keychain operation failed (OSStatus %d)", status)
	}
	return nil
}

func addKey(account string, key []byte) error {
	id := C.CString(account)
	defer C.free(unsafe.Pointer(id))
	return keyStatus(C.saveVaultKey(id, (*C.UInt8)(&key[0]), C.CFIndex(len(key))))
}

func readKey(account string, key []byte) error {
	id := C.CString(account)
	defer C.free(unsafe.Pointer(id))
	return keyStatus(C.loadVaultKey(id, (*C.UInt8)(&key[0]), C.CFIndex(len(key))))
}

func removeKey(account string) error {
	id := C.CString(account)
	defer C.free(unsafe.Pointer(id))
	return keyStatus(C.deleteVaultKey(id))
}
