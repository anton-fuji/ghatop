package term

import "syscall"

const readTermios = syscall.TCGETS
const writeTermios = syscall.TCSETS
