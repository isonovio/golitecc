package liveness

import "golite/arm"

var DEFAULT_INIT_AVAIL_REGISTERS []arm.Register = []arm.Register{
	//arm.X1, arm.X2, arm.X3, arm.X4, arm.X5, arm.X6, arm.X7,
	arm.X9,
	arm.X10, arm.X11, arm.X12, arm.X13, arm.X14, arm.X15, arm.X19, arm.X20, arm.X21, arm.X22,
	arm.X23, arm.X24, arm.X25, arm.X26, arm.X27, arm.X28,
}
