// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import "net/url"

// Params represents query parameters that can encode themselves and build an API request URL.
type Params interface {
	GetEncoded() (string, error)
	BuildPath(baseUrl *url.URL) (string, error)
}
