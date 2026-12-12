// Package emelagen has what a Go program that writes Emela source needs from the language: names
// that are identifiers and not reserved words, string literals, doc comments and the header of a
// generated file. Each follows a section of the Emela specification, cited where it is used.
//
// It does not lay code out. A generator that wants `emela fmt --check` to pass lays out its own
// code, and checks its output with `emela fmt --check`.
package emelagen
