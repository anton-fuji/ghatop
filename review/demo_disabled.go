//go:build !demo

package review

const DemoEnabled = false

// All fixture calls are guarded by DemoEnabled and eliminated at compile time.
var fixtures demoFixtures
