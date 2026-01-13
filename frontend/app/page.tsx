'use client';

import { ConnectButton } from '@rainbow-me/rainbowkit';
import { useWriteContract, useAccount, useReadContract } from 'wagmi';
import { parseEther, formatEther } from 'viem';
import { useState } from 'react';
import { CONTRACT_ABI, CONTRACT_ADDRESS } from '../src/abi';

// Helper to format currency
const formatCurrency = (val: string | undefined) => {
	if (!val) return '0.00';
	return Number(val).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 4 });
};

export default function Home() {
	const { address, isConnected } = useAccount();
	const { writeContractAsync } = useWriteContract();

	// State for inputs
	const [depositAmount, setDepositAmount] = useState('');
	const [borrowAmount, setBorrowAmount] = useState('');
	const [loading, setLoading] = useState(false);

	// --- READS: Fetch Contract Data ---

	// 1. Get ETH Collateral Balance
	const { data: ethCollateralData, refetch: refetchCollateral } = useReadContract({
		address: CONTRACT_ADDRESS,
		abi: CONTRACT_ABI,
		functionName: 'ethCollateral',
		args: address ? [address] : undefined,
		query: { enabled: !!address }, // Only run if wallet connected
	});

	// 2. Get USDC Borrowed Balance
	const { data: usdcBorrowedData, refetch: refetchBorrowed } = useReadContract({
		address: CONTRACT_ADDRESS,
		abi: CONTRACT_ABI,
		functionName: 'usdcBorrowed',
		args: address ? [address] : undefined,
		query: { enabled: !!address },
	});

	// 3. Get Collateral Value in USD (To calculate purchasing power)
	const { data: collateralValueData, refetch: refetchValue } = useReadContract({
		address: CONTRACT_ADDRESS,
		abi: CONTRACT_ABI,
		functionName: 'getCollateralValue',
		args: address ? [address] : undefined,
		query: { enabled: !!address },
	});

	// --- MATH: Calculate Limits ---
	// Assuming contract uses 18 decimals for everything in this Mock
	const ethCollateral = ethCollateralData ? Number(formatEther(ethCollateralData as bigint)) : 0;
	const usdcBorrowed = usdcBorrowedData ? Number(formatEther(usdcBorrowedData as bigint)) : 0;
	const collateralValue = collateralValueData ? Number(formatEther(collateralValueData as bigint)) : 0;

	// Rule: Max LTV is 80% (0.8)
	const maxBorrow = collateralValue * 0.8;
	const availableToBorrow = Math.max(0, maxBorrow - usdcBorrowed);

	// Validation Logic
	const borrowInput = Number(borrowAmount);
	const isExceedingLimit = borrowInput > availableToBorrow;
	const isInvalidInput = borrowInput <= 0 || isNaN(borrowInput);

	// Refresh data after transactions
	const refreshData = () => {
		refetchCollateral();
		refetchBorrowed();
		refetchValue();
	};

	// --- ACTIONS ---

	const handleDeposit = async () => {
		if (!depositAmount) return;
		setLoading(true);
		try {
			await writeContractAsync({
				address: CONTRACT_ADDRESS,
				abi: CONTRACT_ABI,
				functionName: 'depositCollateral',
				value: parseEther(depositAmount),
			});
			alert('✅ Deposit successful!');
			setDepositAmount('');
			refreshData();
		} catch (e) {
			console.error(e);
			alert('❌ Error depositing. Check console.');
		}
		setLoading(false);
	};

	const handleBorrow = async () => {
		if (isExceedingLimit || isInvalidInput) return;
		setLoading(true);
		try {
			await writeContractAsync({
				address: CONTRACT_ADDRESS,
				abi: CONTRACT_ABI,
				functionName: 'borrowUsdc',
				args: [parseEther(borrowAmount)],
			});
			alert('✅ Borrow successful! Check your Go Sentinel terminal.');
			setBorrowAmount('');
			refreshData();
		} catch (e) {
			console.error(e);
			alert('❌ Error borrowing.');
		}
		setLoading(false);
	};

	return (
		<main className="flex min-h-screen flex-col items-center p-12 bg-gray-950 text-white font-sans">
			<div className="z-10 w-full max-w-5xl items-center justify-between font-mono text-sm lg:flex mb-12">
				<p className="fixed left-0 top-0 flex w-full justify-center border-b border-gray-800 bg-gradient-to-b from-gray-900 pb-6 pt-8 backdrop-blur-2xl lg:static lg:w-auto lg:rounded-xl lg:border lg:bg-gray-800 lg:p-4">
					🐹 Chainlink Treasury Sentinel
				</p>
				<div className="fixed bottom-0 left-0 flex h-48 w-full items-end justify-center bg-gradient-to-t from-black via-black lg:static lg:h-auto lg:w-auto lg:bg-none">
					<ConnectButton />
				</div>
			</div>

			{isConnected ? (
				<div className="grid grid-cols-1 lg:grid-cols-3 gap-8 w-full max-w-6xl">
					{/* --- DASHBOARD STATS --- */}
					<div className="lg:col-span-3 grid grid-cols-1 md:grid-cols-3 gap-4 mb-4">
						<div className="bg-gray-900 p-6 rounded-2xl border border-gray-800">
							<p className="text-gray-400 text-xs uppercase tracking-wider">My Collateral</p>
							<p className="text-3xl font-bold text-blue-400">{formatCurrency(ethCollateral.toString())} ETH</p>
							<p className="text-xs text-gray-500 mt-1">≈ ${formatCurrency(collateralValue.toString())} USD</p>
						</div>
						<div className="bg-gray-900 p-6 rounded-2xl border border-gray-800">
							<p className="text-gray-400 text-xs uppercase tracking-wider">Total Borrowed</p>
							<p className="text-3xl font-bold text-red-400">{formatCurrency(usdcBorrowed.toString())} USDC</p>
						</div>
						<div className="bg-gray-900 p-6 rounded-2xl border border-gray-800">
							<p className="text-gray-400 text-xs uppercase tracking-wider">Borrow Power (80% LTV)</p>
							<p className="text-3xl font-bold text-green-400">${formatCurrency(availableToBorrow.toString())}</p>
							<p className="text-xs text-gray-500 mt-1">Available to withdraw</p>
						</div>
					</div>

					{/* --- DEPOSIT CARD --- */}
					<div className="lg:col-span-1 bg-gray-900 p-8 rounded-2xl border border-gray-800 flex flex-col justify-between">
						<div>
							<h2 className="text-2xl font-semibold mb-2">1. Deposit ETH</h2>
							<p className="text-gray-400 text-sm mb-6">Add collateral to increase your credit line.</p>

							<div className="relative mb-4">
								<input
									type="number"
									placeholder="0.00"
									className="w-full bg-gray-950 border border-gray-700 rounded-lg p-4 text-xl focus:border-blue-500 focus:outline-none transition-colors"
									value={depositAmount}
									onChange={(e) => setDepositAmount(e.target.value)}
								/>
								<span className="absolute right-4 top-4 text-gray-500 font-bold">ETH</span>
							</div>
						</div>

						<button
							onClick={handleDeposit}
							disabled={loading || !depositAmount}
							className="w-full bg-blue-600 hover:bg-blue-500 text-white font-bold py-4 rounded-lg transition-all disabled:opacity-50 disabled:cursor-not-allowed mt-4"
						>
							{loading ? 'Processing...' : 'Deposit Collateral'}
						</button>
					</div>

					{/* --- BORROW CARD --- */}
					<div className="lg:col-span-2 bg-gray-900 p-8 rounded-2xl border border-gray-800 flex flex-col justify-between relative overflow-hidden">
						{/* Visual Sentinel Badge */}
						<div className="absolute top-0 right-0 bg-yellow-900/30 text-yellow-500 text-xs font-bold px-3 py-1 rounded-bl-xl border-b border-l border-yellow-900/50">
							⚡ MONITORED BY SENTINEL
						</div>

						<div>
							<h2 className="text-2xl font-semibold mb-2">2. Borrow USDC</h2>
							<p className="text-gray-400 text-sm mb-6">
								Instant liquidity. <span className="text-yellow-500">Go Service will detect this.</span>
							</p>

							<div className="relative mb-2">
								<input
									type="number"
									placeholder="0.00"
									className={`w-full bg-gray-950 border rounded-lg p-4 text-xl focus:outline-none transition-colors ${
										isExceedingLimit ? 'border-red-500 text-red-500' : 'border-gray-700 focus:border-green-500'
									}`}
									value={borrowAmount}
									onChange={(e) => setBorrowAmount(e.target.value)}
								/>
								<span className="absolute right-4 top-4 text-gray-500 font-bold">USDC</span>
							</div>

							{/* Validation Message */}
							<div className="h-6 mb-2">
								{isExceedingLimit && (
									<p className="text-red-500 text-xs font-bold animate-pulse">
										⚠️ Insufficient Collateral! Max available: {formatCurrency(availableToBorrow.toString())} USDC
									</p>
								)}
							</div>
						</div>

						<button
							onClick={handleBorrow}
							disabled={loading || isExceedingLimit || isInvalidInput}
							className={`w-full font-bold py-4 rounded-lg transition-all mt-4 ${
								isExceedingLimit ? 'bg-gray-700 text-gray-500 cursor-not-allowed' : 'bg-green-600 hover:bg-green-500 text-white'
							}`}
						>
							{loading ? 'Processing...' : isExceedingLimit ? 'Limit Exceeded' : 'Borrow USDC'}
						</button>
					</div>
				</div>
			) : (
				<div className="flex flex-col items-center justify-center h-[50vh] text-center">
					<h1 className="text-5xl font-bold mb-4 bg-clip-text text-transparent bg-gradient-to-r from-blue-400 to-green-400">Treasury Protocol</h1>
					<p className="text-gray-400 text-xl max-w-md">Decentralized Lending with off-chain solvency monitoring powered by Go.</p>
					<div className="mt-8 transform scale-125">
						{/* Connect button is handled by header, but visual cue helps */}
						<span className="text-sm text-gray-500">Connect Wallet to Start ↗</span>
					</div>
				</div>
			)}
		</main>
	);
}
