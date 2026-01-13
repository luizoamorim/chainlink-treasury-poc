# Risk Sentinel Service (Go) 🐹

> A high-performance off-chain monitoring service written in **Go** that acts as the Treasury's "Watchdog".

![Stack](https://img.shields.io/badge/Stack-Go%20(Golang)-00ADD8)
![Performance](https://img.shields.io/badge/Performance-High%20Throughput-red)
![Role](https://img.shields.io/badge/Role-Risk%20Monitoring-yellow)

## 📖 Overview

While smart contracts enforce rules on-chain, they cannot "wake up" themselves. This service solves that limitation.

The **Risk Sentinel** connects to the Ethereum network via WebSockets to listen for critical events emitted by the **[EVM Yield Engine](../evm-contracts/README.md)**. It processes logs in real-time to detect solvency threats (like a drop in Health Factor) instantly, faster than any JavaScript-based indexer.

## ⚙️ Architecture

It uses Go's native concurrency (`goroutines`) to handle event streams without blocking.

```mermaid
graph LR
    Contract[🏦 EVM Yield Engine] -- "Emits Borrow/Repay" --> Log(Blockchain Logs)
    Log -- "WebSocket Stream" --> Sentinel(🐹 Go Sentinel)
    Sentinel -- "Parse & Decode" --> Logic{Risk Logic}
    Logic -- "Critical Risk!" --> Alert[🚨 Ops Alert System]
    Logic -- "Safe" --> LogOut[📝 Stdout Logger]
```

## 🚀 Getting Started

Since this is part of a monorepo, ensure you are in the `sentinel-service` directory.

### 1. Prerequisites
* [Go 1.19+](https://go.dev/dl/) installed.
* The **EVM Yield Engine** must be deployed locally (see [evm-contracts](../evm-contracts/README.md)).

### 2. Installation

Download the Go module dependencies:

```bash
cd sentinel-service
go mod tidy
```

### 3. Configuration

You need to tell the Sentinel which contract to watch. Create a `.env` file:

```bash
# Create .env from example (or manually)
touch .env
```

Add the following content (update `CONTRACT_ADDRESS` with the one you got from `forge create`):

```ini
# Local Anvil WebSocket URL
RPC_URL=ws://127.0.0.1:8545

# The address of the deployed SimpleLending contract
CONTRACT_ADDRESS=0xYOUR_DEPLOYED_CONTRACT_ADDRESS_HERE
```

### 4. Running the Service

Start the watchdog:

```bash
go run .
```

You should see output confirming the connection:
> ✅ Chainlink Sentinel Connected!
> 🛡️ Sentinel Active on: 0x...

## 🔍 How it works (Technical Deep Dive)

1.  **Zero-Latency Connection:** Unlike HTTP polling, we dial the RPC via **WebSocket (WSS)** using `ethclient` for millisecond-latency event delivery.
2.  **Topic Filtering:** We set up a specialized `FilterQuery` that listens **only** for the `Borrow(address,uint256)` event signature hash, ignoring all other noise on the blockchain.
3.  **Type-Safe Decoding:** The service uses strict Go structs generated via `abigen`. This ensures that if the smart contract ABI changes, the Go code will fail at compile time (safety first) rather than runtime.
4.  **Human-Readable Alerts:** Raw `Wei` values (e.g., `1000000000000000000`) are converted to human-friendly formats (e.g., `1.0 USDC`) before alerting.

## 🛠️ Stack

* **Language:** Go (Golang)
* **Client:** Go-Ethereum (Geth)
* **Concurrency:** Channels & Goroutines
* **Config:** Godotenv