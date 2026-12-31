package owner

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func expiry(value string) (int64, error) {
	n, e := strconv.ParseInt(value, 10, 64)
	if e != nil || n < 0 {
		return 0, domain.ErrInvalid
	}
	return n, nil
}

func (c *console) local(line string) (string, error) {
	v := c.vault
	if strings.IndexFunc(line, unicode.IsControl) >= 0 {
		return "", domain.ErrInvalid
	}
	cmd, rest, _ := strings.Cut(line, " ")
	args := strings.Split(rest, " ")
	switch cmd {
	case "home":
		if line == "home" {
			return v.Home()
		}
	case "space":
		return "Space created", v.CreateSpace(rest)
	case "connect":
		if len(args) == 4 {
			until, err := expiry(args[3])
			if err != nil {
				return "", err
			}
			return "Connected", v.AddConnection(args[0], args[1], args[2], until)
		}
	case "test":
		return v.TestConnection(rest)
	case "revoke":
		return "Revoked", v.Revoke(rest)
	case "inspect":
		return v.Inspect(rest)
	case "reject":
		return "Rejected", v.Reject(rest)
	case "auto":
		if len(args) == 2 && (args[1] == "on" || args[1] == "off") {
			return "Private preference capture " + args[1], v.Auto(args[0], args[1] == "on")
		}
	case "add":
		a := strings.SplitN(rest, " ", 5)
		if len(a) == 5 {
			until, err := expiry(a[3])
			if err != nil {
				return "", err
			}
			if a[2] == "-" {
				a[2] = ""
			}
			return v.AddRecord(a[0], a[1], a[2], a[4], until)
		}
	case "delete":
		if len(args) == 2 {
			rev, err := strconv.Atoi(args[1])
			if err != nil || rev < 1 {
				return "", domain.ErrInvalid
			}
			return "Deleted", v.Delete(args[0], rev)
		}
	case "grant":
		a := strings.SplitN(rest, " ", 7)
		if len(a) == 7 {
			rev, err := strconv.Atoi(a[1])
			if err != nil || rev < 1 {
				return "", domain.ErrInvalid
			}
			until, err := expiry(a[3])
			if err != nil {
				return "", err
			}
			if a[4] != "true" && a[4] != "false" {
				return "", domain.ErrInvalid
			}
			labels := strings.ReplaceAll(a[5], ",", " ")
			if labels == "-" {
				labels = ""
			}
			return "Granted", v.ShareLabels(a[0], rev, a[2], a[6], until, a[4] == "true", labels)
		}
	case "unshare":
		if len(args) == 2 {
			return "Unshared", v.Unshare(args[0], args[1])
		}
	case "view":
		c.preview = nil
		c.recipient, c.query, _ = strings.Cut(rest, " ")
		preview, err := v.BriefFor(c.recipient, c.query, nil, nil)
		if err != nil {
			return "", err
		}
		if len(preview) == 0 {
			return "No visible matches", nil
		}
		c.preview = preview
		return "For " + c.recipient + ". Clipboard history may sync. Type copy to copy the following bytes.\n" + string(preview), nil
	}
	return "", domain.ErrInvalid
}
