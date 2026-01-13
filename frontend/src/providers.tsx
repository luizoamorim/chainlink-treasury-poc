'use client';

import * as React from 'react';
import { RainbowKitProvider, getDefaultWallets, getDefaultConfig } from '@rainbow-me/rainbowkit';
import { argentWallet, trustWallet, ledgerWallet } from '@rainbow-me/rainbowkit/wallets';
import { foundry } from 'wagmi/chains';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { WagmiProvider } from 'wagmi';

const { wallets } = getDefaultWallets();

// Minimal Wagmi + RainbowKit config
const config = getDefaultConfig({
	appName: 'Chainlink Treasury',
	projectId: 'YOUR_PROJECT_ID', // Any string to test locally
	wallets: [
		...wallets,
		{
			groupName: 'Other',
			wallets: [argentWallet, trustWallet, ledgerWallet],
		},
	],
	chains: [
		foundry, // Using Foundry chain for local testing
	],
	ssr: true,
});

const queryClient = new QueryClient();

export function Providers({ children }: { children: React.ReactNode }) {
	return (
		<WagmiProvider config={config}>
			<QueryClientProvider client={queryClient}>
				<RainbowKitProvider>{children}</RainbowKitProvider>
			</QueryClientProvider>
		</WagmiProvider>
	);
}
