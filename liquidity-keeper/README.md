# Liquidity Keeper & Gas Automation (Node.js) 🤖

> An automated DevOps bot written in **TypeScript** that monitors the Solana Treasury and performs "Auto-Refill" operations to prevent gas starvation.

![Stack](https://img.shields.io/badge/Stack-TypeScript%20%7C%20Node.js-blue)
![Role](https://img.shields.io/badge/Role-Gas%20Management-green)
![Status](https://img.shields.io/badge/Status-Autonomous-yellow)

## 📖 Overview

In high-throughput environments like Solana, operational wallets (like Oracles or Relayers) often run out of SOL for transaction fees, causing downtime.

This **Liquidity Keeper** solves that problem by acting as an autonomous background service. It monitors the **[Solana Treasury Vault](../solana-contracts/README.md)** balance in real-time. If the level drops below a configurable threshold, it automatically executes a **Swap (USDC -> SOL)** and refills the vault, ensuring 99.9% uptime for the bridge operations.

## ⚙️ Architecture

```mermaid
graph LR
    Keeper[🤖 Node.js Keeper]
    RPC[🌐 Solana RPC]
    Vault[🏦 Treasury Vault]
    DEX[💱 Jupiter/DEX]

    Keeper -- "1. Poll Balance (Interval)" --> RPC
    RPC -- "Return Lamports" --> Keeper
    
    Keeper -- "2. Logic: Balance < Threshold?" --> Keeper
    
    rect rgb(30, 30, 30)
        Note right of Keeper: If Low Gas:
        Keeper -- "3. Execute Swap USDC->SOL" --> DEX
        DEX -- "4. Airdrop SOL" --> Vault
    end
```

## 🔐 Key Features

* **Threshold Monitoring:** Configurable `MIN_SOL_THRESHOLD`. If the balance dips below this (e.g., 10 SOL), the refill triggers immediately.
* **Cross-Program Invocation (CPI):** In a production environment, this bot would interact with Jupiter Aggregator. For this POC, it simulates the swap via direct transfers.
* **Resilience:** Built with retry logic and error handling to survive RPC timeouts.

## 🚀 Getting Started

Since this is part of a monorepo, ensure you are in the `liquidity-keeper` directory.

### 1. Prerequisites

* **Node.js 18+**
* **Solana Localnet Running:** You must have the `anchor localnet` running from the `solana-contracts` step.

### 2. Installation

Install the TypeScript dependencies:

```bash
cd liquidity-keeper
npm install
```

### 3. Configuration

Create a `.env` file to store your configuration and the "Keeper" private key (authorized to trade).

```bash
# Create .env
touch .env
```

Add the following content:

```ini
# Connect to the local Anchor validator
RPC_URL=[http://127.0.0.1:8899](http://127.0.0.1:8899)

# The Keypair allowed to sign swaps (JSON Array format)
# You can copy this from your ~/.config/solana/id.json or the test validator logs
PRIVATE_KEY=[123, 45, ...]

# Threshold to trigger refill (in Lamports). Example: 10 SOL
MIN_SOL_THRESHOLD=10000000000
```

### 4. Running the Bot

Start the monitoring service:

```bash
npx ts-node src/index.ts
```

Output should look like this:
> 🤖 Chainlink Treasury Bot Started...
> ✅ Status: Healthy (500.00 SOL)
> ...

## 🧪 How to Test (The "Chaos Monkey" Test)

To demonstrate the auto-refill logic during an interview:

1.  Keep the bot running.
2.  Open `src/index.ts`.
3.  **Modify the Threshold:** Change `MIN_SOL_THRESHOLD` to a value *higher* than the current vault balance (e.g., if vault has 500 SOL, set threshold to 600 SOL).
4.  **Save the file.**
5.  Restart the bot.
6.  **Watch the magic:**
    * 🚨 `ALERTA: Nível Crítico!`
    * 🔄 `EXECUTING SWAP...`
    * ✅ `REFILL CONCLUÍDO. Novo Nível: 550 SOL`

---
*Part of the Chainlink Treasury Showcase.*