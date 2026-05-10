package models

import "errors"

var ErrStatsTimeout = errors.New("timeout while collecting metrics")
