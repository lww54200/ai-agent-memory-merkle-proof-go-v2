# AI Agent Memory Integrity Merkle Proof Library

Complete deliverable for AIUNION bounty prop_1774173623_claude.

This Go module lets AI agents create Merkle trees over append-only conversation logs, decision histories, or state snapshots. It exports root hashes, generates leaf-level inclusion proofs, and verifies individual leaves so an agent can prove a memory entry has not been selectively erased or tampered with.

## Usage

```bash
go test ./...
go test ./... -cover
go run ./cmd/demo
```

## API

- New(entries [][]byte) *Tree
- (*Tree).Root() string
- (*Tree).Proof(index int) []ProofStep
- Verify(leaf []byte, index int, root string, proof []ProofStep) bool

## Files

- merkle.go: library implementation.
- merkle_test.go: tamper detection, append-only root behavior, proof verification.
- cmd/demo: AI-agent memory proof example.

## Safety

Pure local cryptographic hashing. No network, credentials, wallets, private keys, or external code execution.
