// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import "errors"

// ClientOption configures a Client when passed to NewClient.
type ClientOption func(*Client) error

// SetPercentOfRateLimit configures the fraction of the API rate limit (0 to 1) the client may use.
func SetPercentOfRateLimit(maxPercent float64) ClientOption {
	return func(c *Client) error {
		if maxPercent < 0 || maxPercent > 1 {
			return errors.New("max percent must be between 0 (exclusive) and 1 (inclusive)")
		}
		burst := 1 - maxPercent
		c.maxPercentOfLimit = maxPercent
		c.limiterBurst = burst
		return nil
	}
}
