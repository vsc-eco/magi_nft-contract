package main

import (
	"strings"
	// the custom-GC runtime must be linked in by the main package (the sdk
	// package stays free of module-local imports so it can be copied verbatim)
	_ "magi_nft/runtime"

	"magi_nft/sdk"
)

// ========================================
// MAGI Token Contract (ERC-1155 Based)
// ========================================

func main() {
	// placeholder function
}

// =========================
// Initialization Functions
// =========================

// isInit returns true if the token has been initialized.
func isInit() bool {
	i := sdk.StateGetObject("isInit")
	if i == nil {
		return false
	}
	return *i != ""
}

// assertInit aborts execution if token has not been initialized.
func assertInit() {
	if !isInit() {
		sdk.Abort("Token not initialized")
	}
}

// getOwner returns the contract owner address and whether caller is the owner.
// activeCaller is msg.caller, required to have signed with ACTIVE authority
// (NEW-GW-3 contract sibling, audit 2026-11 fix 11.3b): a POSTING-only call
// passes the node's caller check, so without this any dApp holding a user's
// posting key could transfer the user's NFTs or approve an operator. A
// contract caller ("contract:...") is governed by the contract that called.
func activeCaller() *string {
	caller := sdk.GetEnvKey("msg.caller")
	if caller == nil {
		return nil
	}
	if strings.HasPrefix(*caller, "contract:") {
		return caller
	}
	for _, a := range sdk.GetEnv().Sender.RequiredAuths {
		if string(a) == *caller {
			return caller
		}
	}
	sdk.Abort("active authority required (posting authority cannot move NFTs or change the collection)")
	return nil
}

func getOwner() (string, bool) {
	i := sdk.StateGetObject("owner")
	if i == nil {
		return "", false
	}
	if *i == "" {
		return "", false
	}
	caller := activeCaller()
	if caller == nil {
		return *i, false
	}
	return *i, *i == *caller
}

// getOwnerAddress returns just the contract owner address without checking the caller.
// Use this when you only need the owner address (e.g., soulbound checks) to avoid
// a redundant GetEnvKey("msg.caller") read.
func getOwnerAddress() string {
	i := sdk.StateGetObject("owner")
	if i == nil || *i == "" {
		return ""
	}
	return *i
}

// =========================
// Pausable Functions
// =========================

// isPaused returns true if the contract is paused.
func isPaused() bool {
	p := sdk.StateGetObject("paused")
	if p == nil {
		return false
	}
	return *p == "1"
}

// assertNotPaused aborts execution if contract is paused.
func assertNotPaused() {
	if isPaused() {
		sdk.Abort("Contract is paused")
	}
}
