package web

import (
	"ntpdir/internal/core"
)

func init() { core.VmacAutoOff.Store(true) }
