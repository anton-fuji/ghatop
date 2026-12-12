package term

import "syscall"

const readTermios = syscall.TIOCGETA
const writeTermios = syscall.TIOCSETA
