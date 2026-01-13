# Chainlink Treasury Sentinel (Go Service) 🐹

> An off-chain monitoring service written in **Go** that listens to the `SimpleLending` smart contract events in real-time.

This service acts as a "Watchdog" for the treasury protocol. Utilizing Go's native performance and concurrency (goroutines), it connects to the blockchain via WebSocket to detect critical solvency events instantly.

## ⚙️ Architecture

```mermaid
graph LR
    A[Blockchain Node] -- WebSocket (Logs) --> B(Go Sentinel)
    B -- Parse Log --> C{Event Type}
    C -- "Borrow()" --> D[🚨 Alert System]
```

## 🚀 Getting Started

### Prerequisites
* [Go 1.19+](https://go.dev/dl/)
* An active blockchain node (Anvil or Alchemy) with the `SimpleLending` contract deployed.

### Installation

1. Clone the repo and navigate to the sentinel folder:
   ```bash
   cd sentinel
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Generate the Go bindings (Optional - Only if ABI changed):
   *Note: The `lending.go` file is already included, but if you change the Solidity contract, regenerate it:*
   ```bash
   # Requires abigen tool
   abigen --abi SimpleLending.abi --pkg main --type SimpleLending --out lending.go
   ```

### Configuration

Create a `.env` file in the root of the `sentinel` directory:

```ini
RPC_URL=ws://127.0.0.1:8545
CONTRACT_ADDRESS=0xYOUR_DEPLOYED_CONTRACT_ADDRESS
```

### Usage

Run the service:

```bash
go run .
```

You should see:
> ✅ Chainlink Sentinel Connected!
> 🛡️ Sentinel Active on: 0x...

## 🔍 How it works

1. **Connection:** Dials the RPC WebSocket using `ethclient`.
2. **Filtering:** Sets up a `FilterQuery` specifically for the `Borrow(address,uint256)` event signature topics.
3. **Decoding:** Uses the generated `abigen` bindings (`lending.go`) to unpack the raw log data into a struct.
4. **Alerting:** Formats the Wei values to Human-readable USDC and prints a structured alert to stdout.

## 🛠️ Stack
* **Language:** Go (Golang)
* **Library:** Go-Ethereum (Geth)
* **Utils:** Godotenv