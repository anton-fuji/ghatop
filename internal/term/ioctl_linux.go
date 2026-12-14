package term

import (
	"syscall"
	"unsafe"
)

const readTermios = syscall.TCGETS
const writeTermios = syscall.TCSETS

func selectInput(n int, read *syscall.FdSet) error {
	_, err := syscall.Select(n, read, nil, nil, nil)
	return err
}

func restore(fd uintptr, original *syscall.Termios) {
	ioctl(fd, writeTermios, unsafe.Pointer(original))
}
