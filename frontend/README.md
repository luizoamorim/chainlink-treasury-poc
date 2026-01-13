# Chainlink Treasury DApp 🏦

> A modern DeFi interface built with **Next.js**, **RainbowKit**, and **Wagmi** to interact with the SimpleLending protocol.

This frontend allows users to deposit ETH collateral and borrow USDC against it. It features real-time solvency checks, dynamic "Borrow Power" calculation, and instant feedback loops that trigger the off-chain **Go Sentinel** service.

## ⚡ Features

* **Real-Time Data:** Fetches on-chain data (Collateral, Debt, LTV) using `wagmi` hooks.
* **Smart Validation:** Prevents users from borrowing more than the protocol's max LTV (80%), avoiding revert errors.
* **Wallet Management:** Seamless connection via **RainbowKit** (Metamask, Ledger, etc.).
* **Responsive UI:** Built with **TailwindCSS** for a dark-mode, professional DeFi aesthetic.
* **Local Dev Ready:** Pre-configured to work with Foundry/Anvil local chains.

## 🛠️ Tech Stack

* **Framework:** [Next.js 14](https://nextjs.org/) (App Router)
* **Web3 Hooks:** [Wagmi v2](https://wagmi.sh/)
* **Wallet UI:** [RainbowKit](https://www.rainbowkit.com/)
* **Blockchain Lib:** [Viem](https://viem.sh/)
* **Styling:** [TailwindCSS](https://tailwindcss.com/)

## 🚀 Getting Started

### Prerequisites

* Node.js 18+
* Anvil (Foundry) running locally with the contracts deployed.
* Metamask (or any Web3 wallet) configured for Localhost.

### Installation

1. Navigate to the frontend directory:
   ```bash
   cd frontend
   ```

2. Install dependencies:
   ```bash
   npm install
   # or
   yarn install
   ```

3. **Configuration:**
   Ensure the `src/abi.ts` file contains the correct **Contract Address** from your latest Anvil deploy.
   ```typescript
   // src/abi.ts
   export const CONTRACT_ADDRESS = "0x..."; // <--- Update this if you redeploy!
   ```

### Running the App

Start the development server:

```bash
npm run dev
```

Open [http://localhost:3000](http://localhost:3000) with your browser.

## 🧪 How to Test

1. **Connect Wallet:** Use the button in the top right (Connect to Anvil/Localhost).
2. **Deposit ETH:** Enter an amount (e.g., `2 ETH`) and confirm.
   * *Observation:* Watch your "Borrow Power" increase in the dashboard.
3. **Borrow USDC:** Enter an amount within your limit (e.g., `500 USDC`).
   * *Trigger:* This action emits a `Borrow` event on-chain.
   * *Sentinel:* Switch to your **Go Terminal** to see the risk alert trigger instantly!

## 🔧 Troubleshooting

* **"Internal JSON-RPC error" / Nonce Mismatch:**
  If you restarted Anvil, reset your Metamask account:
  *Settings -> Advanced -> Clear activity and nonce data.*

* **"Chain ID Invalid":**
  Ensure Anvil is running with `--chain-id 31337` and Metamask is set to Network ID `31337`.

---

*Part of the Chainlink Technical POC.*