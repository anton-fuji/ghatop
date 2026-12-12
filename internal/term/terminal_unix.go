//go:build darwin || linux

package term

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

type Terminal struct {
	in, out  *os.File
	original syscall.Termios
	mouse    bool
}

func Open(in, out *os.File, mouse bool) (*Terminal, error) {
	t := &Terminal{in: in, out: out, mouse: mouse}
	if err := ioctl(in.Fd(), readTermios, unsafe.Pointer(&t.original)); err != nil {
		return nil, fmt.Errorf("interactive terminal required: %w", err)
	}
	if _, _, err := t.Size(); err != nil {
		return nil, fmt.Errorf("terminal output required: %w", err)
	}
	raw := t.original
	raw.Iflag &^= syscall.ICRNL | syscall.IXON | syscall.ISTRIP
	raw.Lflag &^= syscall.ICANON | syscall.ECHO | syscall.ISIG | syscall.IEXTEN
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if err := ioctl(in.Fd(), writeTermios, unsafe.Pointer(&raw)); err != nil {
		return nil, err
	}
	enter := "\x1b[?1049h\x1b[?25l\x1b[?7l"
	if mouse {
		// Request SGR coordinates before enabling button and drag reports.
		enter += "\x1b[?1006h\x1b[?1002h"
	}
	if _, err := fmt.Fprint(out, enter); err != nil {
		t.Close()
		return nil, err
	}
	return t, nil
}

func (t *Terminal) Close() {
	if t.mouse {
		fmt.Fprint(t.out, "\x1b[?1002l\x1b[?1006l")
	}
	fmt.Fprint(t.out, "\x1b[0m\x1b[?7h\x1b[?25h\x1b[?1049l")
	ioctl(t.in.Fd(), writeTermios, unsafe.Pointer(&t.original))
}

func (t *Terminal) Size() (int, int, error) {
	var size struct{ rows, cols, xpixels, ypixels uint16 }
	err := ioctl(t.out.Fd(), syscall.TIOCGWINSZ, unsafe.Pointer(&size))
	return int(size.cols), int(size.rows), err
}

func ioctl(fd, request uintptr, value unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, request, uintptr(value))
	if errno != 0 {
		return errno
	}
	return nil
}
