package demoseed

import "io/fs"

// SetStock swaps the folder of real pictures for one test and returns the way back.
func SetStock(f fs.FS) func() {
	old := stock
	stock = f
	return func() { stock = old }
}
