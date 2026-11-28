package cluster

import (
	"ntpdir/internal/core"
)

func init() { core.VmacAutoOff.Store(true) }
