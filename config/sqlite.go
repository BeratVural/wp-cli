// SPDX-License-Identifier: AGPL-3.0-only

package config

import "net/url"

// SQLiteDSN escapes file paths before attaching SQLite options. Characters
// such as ? and # in an XDG directory must never become URI options.
func SQLiteDSN(path string, options url.Values) string {
	return (&url.URL{Scheme: "file", Path: path, RawQuery: options.Encode()}).String()
}
