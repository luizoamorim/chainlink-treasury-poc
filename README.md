# 🌉 Chainlink Treasury & Cross-Chain Architecture

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Stack](https://img.shields.io/badge/stack-Solidity%20%7C%20Rust%20%7C%20Go%20%7C%20TypeScript-orange)
![Architecture](https://img.shields.io/badge/architecture-Cross--Chain%20Monorepo-purple)

## 📋 Executive Summary

This repository represents a **holistic technical case study** on how a major protocol treasury (like Chainlink's) operates across multiple environments. It moves beyond simple smart contracts to demonstrate full-cycle infrastructure: **Asset Management**, **Risk Monitoring**, and **Cross-Chain Interoperability**.

The system is architected as a **Polyglot Monorepo**, leveraging the best tool for each specific domain:
* **EVM (Ethereum):** Solidity & Foundry for Yield Markets.
* **SVM (Solana):** Rust & Anchor for High-Frequency Bridging.
* **Off-Chain Infra:** Go (Golang) for low-latency monitoring and Node.js for automated DevOps tasks.

---

## 🏗 High-Level Architecture

The project mimics a "Hub-and-Spoke" treasury model, orchestrated by decentralized contracts and secure off-chain Keepers.

```mermaid
graph TD
    subgraph "Ethereum Domain (Yield & Security)"
        Lending["🏦 EVM Lending Protocol"]
        Oracle["🔮 Chainlink Price Feeds"]
        Sentinel["🐹 Go Sentinel Service"]
        
        Lending <--> Oracle
        Lending --> Sentinel
    end

    subgraph "Solana Domain (Operations & Liquidity)"
        Bridge["⚙️ Anchor Vault & Bridge"]
        GasBot["🤖 Gas Liquidity Keeper"]
        CCTP["Circle CCTP Sim"]
        
        Bridge <--> GasBot
        Bridge <--> CCTP
    end

    subgraph "User Interface"
        Dashboard["💻 Next.js Dashboard"]
    end

    Ops("👷 Ops Team")

    Sentinel -- "🚨 Solvency Alerts" --> Ops
    GasBot -- "⛽ Auto-Refill SOL" --> Bridge
    Dashboard --> Lending
```

---

## 🧩 System Modules

Each directory in this monorepo is a self-contained service with its own build system and documentation.

| Service | Technology | Role | Documentation |
| :--- | :--- | :--- | :--- |
| **Yield Engine** | Solidity / Foundry | Institutional Lending Protocol with atomic solvency checks. | [View EVM Docs](./evm-contracts/README.md) |
| **Bridge Vault** | Rust / Anchor | Secure Solana vault implementing Access Control and Token Minting. | [View Solana Docs](./solana-contracts/README.md) |
| **Risk Sentinel** | Go (Golang) | Real-time watchdog monitoring health factors via WebSockets. | [View Sentinel Docs](./sentinel-service/README.md) |
| **Liquidity Keeper** | TypeScript / Node | Automated bot that swaps USDC for SOL to prevent Oracle gas starvation. | [View Keeper Docs](./liquidity-keeper/README.md) |
| **Dashboard** | Next.js / Wagmi | Unified interface for Treasury Managers. | [View Frontend Docs](./frontend/README.md) |

---

## 🚀 Getting Started

This project is organized as a monorepo. To run or test a specific service, navigate to its directory and follow the local instructions.

### 1. Testing the Smart Contracts
**Ethereum (Foundry):**
```bash
cd evm-contracts
forge install
forge test
```

**Solana (Anchor):**
```bash
cd solana-contracts
anchor test
```

### 2. Running the Infrastructure
**Risk Sentinel (Go):**
```bash
cd sentinel-service
go run .
```

**Gas Automation Bot (Node.js):**
```bash
cd liquidity-keeper
npm install
npx ts-node index.ts
```

---

## 💡 Engineering Philosophy

* **Security First:** All contracts implement Checks-Effects-Interactions patterns and utilize decentralized oracles for valuation to prevent flash-loan attacks.
* **Polyglot Infrastructure:** We do not force a single language. We use **Rust** for Solana performance, **Solidity** for EVM standards, and **Go** for high-throughput data processing.
* **Real-World Simulation:** Avoids mocks where possible, favoring Mainnet Forks (Foundry) and integration tests (Anchor) against local validators.

---
*Developed as a Technical Showcase for Chainlink Labs.*