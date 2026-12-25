package data

import "github.com/helix-bedrock/helix-data/olditem"

// OldItemNames are the item names from before they changed (olditem.Names).
type OldItemNames = olditem.Names

// ReadOldItemNames reads the old item names. Each call decodes a fresh copy.
func ReadOldItemNames() (*OldItemNames, error) { return olditem.Read() }
