// © Roscoe Skeens <web@rskeens.com>
// SPDX-License-Identifier: MIT

// Package help provides helper types for usage messages.
//
// Convenience for apps needing uniform usage strings.
package help

// Help describes a command's arg and usage.
//
// Desc is stored as err returned from [tidycli.Cmd.Help].
// Propagates through normal err paths.
type Help struct {
	Arg  string
	Desc error
}

// Helps is collection of [Help] entries.
type Helps []Help
