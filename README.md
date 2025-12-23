# Proof-of-Work API (Go)

This project implements a simple **Proof-of-Work (PoW) API** using Go. It demonstrates how to protect API endpoints from automated abuse by requiring clients to solve a computational puzzle before accessing resources.

## Features

- Generates HMAC-based challenges for clients
- Configurable difficulty for PoW
- Verifies client solutions with expiry checks
- Prevents replay attacks and enforces challenge expiration
- Logs server activity for debugging and monitoring

## How It Works

1. **Client requests a challenge** via `GET /`.
2. Server generates a challenge (HMAC + timestamp) and sends it with difficulty and expiry.
3. **Client solves the PoW puzzle** by finding a nonce that satisfies the required number of leading zero bits in the hash.
4. Client submits the solution via `POST /` along with the challenge and expiry.
5. Server verifies:
   - HMAC integrity of the challenge
   - Expiry timestamp
   - PoW solution correctness
6. Request is accepted only if all checks pass.
