package term

import (
	"syscall"
	"unsafe"
)

const readTermios = syscall.TIOCGETA
const writeTermios = syscall.TIOCSETA

func selectInput(n int, read *syscall.FdSet) error {
	return syscall.Select(n, read, nil, nil, nil)
}

func restore(fd uintptr, original *syscall.Termios) {
	ioctl(fd, writeTermios, unsafe.Pointer(original))

	// Darwin sets PENDIN on the return to canonical mode. Querying the
	// input queue processes it without flushing or consuming queued keys.
	if original.Lflag&syscall.PENDIN == 0 {
		const fionread = 0x4004667f // _IOR('f', 127, int)
		var queued int32
		ioctl(fd, fionread, unsafe.Pointer(&queued))
	}
}
