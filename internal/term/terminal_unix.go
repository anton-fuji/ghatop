//go:build darwin || linux

package term

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

type Terminal struct {
	in, out  *os.File
	original syscall.Termios
}

func Open(in, out *os.File) (*Terminal, error) {
	t := &Terminal{in: in, out: out}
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
	if _, err := fmt.Fprint(out, "\x1b[?1049h\x1b[?25l\x1b[?7l"); err != nil {
		t.Close()
		return nil, err
	}
	return t, nil
}

func (t *Terminal) Close() {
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

const (
	Up rune = -1 - iota
	Down
	Left
	Right
	Home
	End
	PageUp
	PageDown
	Delete
)

func (t *Terminal) Keys(ctx context.Context) <-chan rune {
	in := make(chan rune)
	go func() {
		defer close(in)
		reader := bufio.NewReader(t.in)
		for {
			key, _, err := reader.ReadRune()
			if err != nil {
				return
			}
			select {
			case in <- key:
			case <-ctx.Done():
				return
			}
		}
	}()
	out := make(chan rune)
	go decodeKeys(ctx, in, out)
	return out
}

func decodeKeys(ctx context.Context, in <-chan rune, out chan<- rune) {
	defer close(out)
	sequences := map[string]rune{
		"[A": Up, "[B": Down, "[C": Right, "[D": Left,
		"OA": Up, "OB": Down, "OC": Right, "OD": Left,
		"[H": Home, "[F": End, "OH": Home, "OF": End,
		"[1~": Home, "[4~": End, "[3~": Delete, "[5~": PageUp, "[6~": PageDown,
	}
	var timeout <-chan time.Time
	var timer *time.Timer
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	sequence := ""
	emit := func(key rune) bool {
		select {
		case out <- key:
			return true
		case <-ctx.Done():
			return false
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-timeout:
			timeout = nil
			if sequence == "" && !emit(27) {
				return
			}
		case key, ok := <-in:
			if !ok {
				return
			}
			if timeout != nil {
				if sequence == "" && key != '[' && key != 'O' {
					timer.Stop()
					timeout = nil
					if !emit(27) {
						return
					}
				} else {
					sequence += string(key)
					if len(sequence) > 1 && (key >= '@' && key <= '~' || len(sequence) >= 16) {
						timer.Stop()
						timeout = nil
						if mapped, exists := sequences[sequence]; exists && !emit(mapped) {
							return
						}
					}
					continue
				}
			}
			if key == 27 {
				sequence = ""
				timer = time.NewTimer(45 * time.Millisecond)
				timeout = timer.C
			} else if !emit(key) {
				return
			}
		}
	}
}
