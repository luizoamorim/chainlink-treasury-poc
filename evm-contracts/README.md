# EVM Yield Engine (Solidity) 🏦

> The institutional lending protocol layer of the Chainlink Treasury, built with **Foundry** and secured by **Chainlink Data Feeds**.

![Stack](https://img.shields.io/badge/Stack-Solidity%20%7C%20Foundry-blue)
![Security](https://img.shields.io/badge/Security-Chainlink%20Oracle-375BD2)
![Audit](https://img.shields.io/badge/Audit-Slither-green)

## 📖 Overview

This module acts as the **Asset Management Layer** of the treasury architecture. It implements an over-collateralized lending pool where the Treasury utilizes DeFi primitives to manage liquidity and yield.

Unlike standard DeFi forks, this engine is designed with **Strict Solvency Controls** suitable for institutional operations, utilizing atomic checks against Chainlink Oracles before any asset leaves the vault.

## 🏗️ Architecture

The system is composed of two main contracts:

1.  **`SimpleLending.sol`**: The core logic handler.
    * **Risk Engine:** Enforces a 50% Loan-to-Value (LTV) ratio.
    * **Oracle Integration:** Consumes the `ETH/USD` Chainlink Data Feed on Mainnet to calculate real-time collateral valuation.
    * **Event Emitter:** Emits critical `Borrow` and `Repay` events consumed by the off-chain **[Sentinel Service](../sentinel-service/README.md)**.

2.  **`MockUSDC.sol`**: An ERC-20 token used to simulate stablecoin liquidity seeding during Mainnet Fork tests.

### Workflow Diagram

```mermaid
sequenceDiagram
    participant User as 👤 Treasury Manager
    participant Contract as 🏦 LendingPool
    participant Oracle as 🔮 Chainlink Feed
    participant Token as 💰 USDC Contract

    User->>Contract: 1. call borrowUsdc($1000)
    
    rect rgb(30, 30, 30)
        Note right of Contract: Risk Assessment Phase
        Contract->>Contract: Get User ETH Balance
        Contract->>Oracle: 2. latestRoundData() (Get ETH Price)
        Oracle-->>Contract: Return Price ($2,500)
        Contract->>Contract: 3. Calculate Collateral Value
        Contract->>Contract: 4. Check LTV (Max Debt < 50%)
    end
    
    alt Health Factor OK
        Contract->>Contract: Update User Debt (+ $1000)
        Contract->>Token: 5. transfer($1000, to: User)
        Token-->>User: 6. Tokens Received
        Contract-->>User: Emit Borrow Event
    else Health Factor Low
        Contract-->>User: ❌ REVERT transaction
    end
```

## 🔐 Key Features (Why Chainlink?)

* **Trust-Minimized Valuation:** Instead of relying on centralized price sources or AMM TWAPs, the protocol uses Chainlink's decentralized aggregator network to determine asset value, preventing flash-loan manipulation attacks.
* **Atomic Solvency Checks:** Every borrow action is atomically validated against the user's Health Factor. If the collateral value drops or debt increases beyond the LTV threshold, the transaction reverts instantly.
* **Mainnet Fork Testing:** The test suite utilizes Foundry's fork capabilities to interact with the **live Chainlink Aggregator** on Ethereum Mainnet, ensuring the code works with real-world data.

## 🛡️ Security & Static Analysis (Slither)

This project uses **Slither** for static analysis to ensure code safety and gas optimization.

### Audit Notes (Design Choices)

We have addressed common Slither warnings with specific architectural decisions:

1.  **Reentrancy (`borrowUsdc`):**
    * *Defense:* The protocol strictly follows the **Checks-Effects-Interactions** pattern. Internal balances are updated *before* any external token transfer.
2.  **Timestamp Dependence:**
    * *Defense:* Used intentionally to validate Chainlink Oracle data freshness. We reject prices older than 1 hour to prevent Stale Price attacks.
3.  **Low-Level Calls:**
    * *Defense:* `.transfer` sends a fixed gas amount (2300), which breaks compatibility with smart contract wallets (Gnosis Safe). We use `.call` with a success check, which is the modern Solidity standard.

## 🚀 Getting Started

Since this is part of a monorepo, ensure you are in the `evm-contracts` directory.

### 1. Installation

Install Foundry dependencies (OpenZeppelin & Chainlink):

```bash
cd evm-contracts
forge install
```

### 2. Running Tests (Mainnet Fork)

To test the integration with the real Chainlink Oracle, we fork the Ethereum Mainnet.

*Note: You will need an RPC URL (Alchemy/Infura).*

```bash
# Run tests with a fork
forge test --fork-url [https://eth-mainnet.g.alchemy.com/v2/YOUR_API_KEY](https://eth-mainnet.g.alchemy.com/v2/YOUR_API_KEY) -vv
```

### 3. Deployment (Local Anvil)

To spin up a local node for the Frontend to connect:

```bash
# Start Anvil
anvil

# In a new terminal, deploy the contract
forge create --rpc-url [http://127.0.0.1:8545](http://127.0.0.1:8545) --private-key 0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80 src/SimpleLending.sol:SimpleLending --constructor-args 0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419 0xUSDC_ADDRESS
```