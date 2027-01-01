package main

// NewRootCmd lets a test run the real command with its own streams.
var NewRootCmd = newRootCmd

// Execute and SignalContext are main's two halves, so a test can drive them.
var (
	Execute       = execute
	SignalContext = signalContext
)
