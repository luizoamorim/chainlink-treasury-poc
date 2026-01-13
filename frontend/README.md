# Treasury Dashboard (Next.js) 💻

> A modern DeFi interface built with **Next.js**, **RainbowKit**, and **Wagmi** that serves as the "Cockpit" for Treasury Managers.

![Stack](https://img.shields.io/badge/Stack-Next.js%20%7C%20Wagmi%20%7C%20RainbowKit-black)
![Type](https://img.shields.io/badge/Type-Frontend-blue)
![Integration](https://img.shields.io/badge/Integration-Foundry%20Localnet-orange)

## 📖 Overview

This frontend provides a real-time visualization of the **[EVM Yield Engine](../evm-contracts/README.md)**. It allows treasury operators to deposit Collateral (ETH) and borrow liquidity (USDC) while monitoring their Health Factor in real-time.

It is designed to demonstrate the "Cause" part of the "Cause & Effect" system:
* **Cause:** User borrows funds here.
* **Effect:** The [Sentinel Service](../sentinel-service/README.md) detects the solvency change and emits alerts.

## 🏗️ Architecture

```mermaid
graph LR
    User((👤 Manager))
    
    subgraph "Frontend Layer"
        UI[💻 Dashboard UI]
        Hooks[🪝 Wagmi Hooks]
    end
    
    subgraph "Blockchain Layer (Localhost)"
        Node[⛓️ Anvil Node]
        Contract[📜 SimpleLending.sol]
    end
    
    subgraph "Off-Chain Layer"
        Sentinel[🐹 Go Sentinel]
    end

    User -- "Click Borrow" --> UI
    UI -- "Sign Tx" --> Hooks
    Hooks -- "JSON-RPC" --> Node
    Node -- "Execute" --> Contract
    Contract -- "Emit Event" --> Node
    Node -.-> Sentinel
```

## ⚡ Features

* **Real-Time Solvency Check:** Prevents users from submitting transactions if the resulting LTV (Loan-To-Value) exceeds 80%, saving gas on failed reverts.
* **Dynamic Borrow Power:** Automatically calculates how much USDC can be borrowed based on the real-time Chainlink ETH Price Feed.
* **Wallet Integration:** Seamless connection via **RainbowKit** (supports MetaMask, Ledger, etc.).

## 🚀 Getting Started

Since this is part of a monorepo, ensure you are in the `frontend` directory.

### 1. Prerequisites
* **Node.js 18+**
* **Anvil Running:** You must have the local blockchain running from the `evm-contracts` step.
* **MetaMask:** Configured for Localhost 8545 (`Chain ID: 31337`).

### 2. Installation

Install the dependencies:

```bash
cd frontend
npm install
# or
yarn install
```

### 3. Configuration (Critical Step) ⚠️

You need to point the frontend to your specific local deployment.
Open `src/abi.ts` and update the `CONTRACT_ADDRESS` with the one you received from the `forge create` command in the `evm-contracts` step.

```typescript
// src/abi.ts
export const CONTRACT_ADDRESS = "0x..."; // <--- PASTE YOUR DEPLOYED ADDRESS HERE
```

### 4. Running the App

Start the development server:

```bash
npm run dev
```

Open [http://localhost:3000](http://localhost:3000) in your browser.

## 🧪 How to Demo (Interview Flow)

1.  **Setup:** Ensure `Anvil` is running in Terminal A and `Go Sentinel` is running in Terminal B.
2.  **Connect:** Click "Connect Wallet" (top right) and select a funded Anvil account.
3.  **Deposit:** Enter `10 ETH` and confirm. Watch your "Borrow Power" skyrocket.
4.  **Trigger the Sentinel:**
    * Borrow a safe amount (e.g., `500 USDC`).
    * **Look at Terminal B (Go Sentinel):** You should see a "✅ Solvency Check Passed" log instantly.
    * *Optional:* Try to borrow max amount to see the UI validation block you.

## 🔧 Troubleshooting

* **"Internal JSON-RPC error" / Nonce Mismatch:**
    * This happens when you restart Anvil (resetting the chain) but MetaMask still remembers the old transaction count.
    * *Fix:* Open MetaMask -> Settings -> Advanced -> **Clear activity and nonce data**.
* **"Chain ID Invalid":**
    * Ensure your MetaMask Localhost network is set to Chain ID `31337` (Foundry default).

---
*Part of the Chainlink Treasury Showcase.*