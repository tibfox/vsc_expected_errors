package main

import (
	"expected_failures/sdk"
)

// main is required for WASM targets; contract logic is exposed via exported functions.
func main() {}

//go:wasmexport set_state
func SetState(stateKey *string) *string {
	sdk.Log(*stateKey)
	sdk.StateSetObject(*stateKey, "test")
	return nil
}

//go:wasmexport get_state
func GetState(stateKey *string) *string {
	sdk.Log(*stateKey)
	ptr := sdk.StateGetObject(*stateKey)
	if ptr == nil || *ptr == "" {
		sdk.Abort("key not found")
	}
	return ptr
}
