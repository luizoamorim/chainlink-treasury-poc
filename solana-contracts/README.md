# Solana Treasury Vault & Bridge (Rust/Anchor) 🦀

> The high-performance Treasury Vault built on **Solana**, featuring hybrid asset bridging and automated liquidity management via **Anchor Framework**.

![Stack](https://img.shields.io/badge/Stack-Rust%20%7C%20Anchor-orange)
![Network](https://img.shields.io/badge/Network-Solana%20(SVM)-green)
![Security](https://img.shields.io/badge/Security-PDA%20Access%20Control-blue)

## 📖 Overview

This module acts as the **Operational Hub** of the Chainlink Treasury. Unlike the EVM layer (focused on lending/yield), this Solana program focuses on **Speed and Settlement**.

It implements a **Hybrid Bridging Architecture** that supports:
1.  **Wrapped Assets (Lock & Mint):** For bridging generic tokens like LINK.
2.  **Native Stablecoins (Burn & Mint):** Simulating Circle's CCTP for capital-efficient USDC transfers.
3.  **Automated Refill:** Interfaces designed to be called by the off-chain **[Liquidity Keeper](../liquidity-keeper/README.md)** to ensure the vault never runs out of SOL for gas.

## ⚙️ Architecture

The program relies heavily on **PDAs (Program Derived Addresses)** to ensure that the Treasury's funds are strictly owned by the program logic, not by a private key that could be compromised.

```mermaid
graph TD
    Keeper["🤖 Liquidity Keeper (Off-Chain)"]
    
    subgraph "Solana SVM (On-Chain)"
        Program["⚙️ Anchor Treasury Program"]
        VaultPDA["🔒 Vault PDA (Authority)"]
        State["📝 Config State"]
        
        MintA("🪙 wLINK Mint")
        MintB("💵 USDC Mint (CCTP)")
    end

    Keeper -- "1. Sign & Mint (Proof)" --> Program
    Keeper -- "2. Monitor Gas" --> State
    
    Program <--> State
    Program -- "Seeds / Bump" --> VaultPDA
    VaultPDA -- "CPI: MintTo" --> MintA
    VaultPDA -- "CPI: MintTo" --> MintB
```

## 🔐 Key Features

### 1. Strict Access Control (The "OnlyOwner" Pattern)
We utilize Anchor's strict account validation. Critical instructions (like `mint_token` or `withdraw_fees`) are guarded by `#[account(constraint = ...)]` macros, ensuring only the authorized **Liquidity Keeper** keypair can trigger specific actions.

### 2. Hybrid Asset Support
* **Standard SPL Tokens:** Implements the classic "Lock on Eth -> Mint on Sol" pattern.
* **CCTP Simulation:** A specialized module that mocks the `receive_message` flow of Circle's Cross-Chain Transfer Protocol, allowing for native USDC minting logic.

### 3. Gas Solvency Interface
The contract exposes public state variables regarding its SOL balance. This design allows the off-chain **Liquidity Keeper** to read the `rent_exempt` status and `lamports` balance without needing to parse complex transaction history, enabling the "Auto-Refill" logic.

## 🚀 Getting Started

Since this is part of a monorepo, ensure you are in the `solana-contracts` directory.

### 1. Prerequisites
* [Rust & Cargo](https://rustup.rs/)
* [Solana Tool Suite](https://docs.solana.com/cli/install-solana-cli-tools)
* [Anchor AVM](https://www.anchor-lang.com/docs/installation)

### 2. Installation & Build

Install dependencies and build the BPF program:

```bash
cd solana-contracts
anchor build
```

*Note: This will generate the IDL (Interface Description Language) required by the Frontend and the Keeper.*

### 3. Running Tests (Localnet)

We use a full Localnet simulation to test the bridging logic. This spins up a local validator, deploys the program, and runs the TypeScript integration tests.

```bash
anchor test
```

> **Observation:** You will see the "Gas Refill" logic being simulated in the test logs, where the test suite acts as a mock Keeper.

## 📂 Structure

* `programs/solana_bridge`: The Rust source code.
* `tests/`: TypeScript integration tests (Mocha/Chai).
* `Anchor.toml`: Network and wallet configuration.

---
*Part of the Chainlink Treasury Showcase.*