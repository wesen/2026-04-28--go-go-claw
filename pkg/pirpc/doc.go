// Package pirpc provides a small Go client for pi's JSONL RPC mode.
//
// The package owns subprocess framing and lifecycle only. It does not implement
// an agent loop and does not interpret domain-specific tool results. Callers can
// use the low-level RPCClient when they want raw frame streams, or Session when
// they want the common managed pattern of prompt → frames → agent_end.
package pirpc
