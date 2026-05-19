// Package clawrun exposes the reusable Claw execution substrate.
//
// A run is a bounded agent execution with an input SQLite database, an output
// SQLite database, a pi session file, and either local or Dockerized pi runtime
// execution. The package is intentionally domain-neutral: callers decide what
// goes into the input DB, what domain tables are added to the output DB, and how
// raw RPC frames/tool results are interpreted.
package clawrun
