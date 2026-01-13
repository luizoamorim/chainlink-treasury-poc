export const CONTRACT_ADDRESS = '0x82BBAA3B0982D88741B275aE1752DB85CAfe3c65';

export const CONTRACT_ABI = [
	{
		type: 'constructor',
		inputs: [
			{ name: '_tokenAddress', type: 'address', internalType: 'address' },
			{ name: '_priceFeedAddress', type: 'address', internalType: 'address' },
		],
		stateMutability: 'nonpayable',
	},
	{ type: 'function', name: 'LTV', inputs: [], outputs: [{ name: '', type: 'uint256', internalType: 'uint256' }], stateMutability: 'view' },
	{ type: 'function', name: 'PRICE_FEED', inputs: [], outputs: [{ name: '', type: 'address', internalType: 'contract AggregatorV3Interface' }], stateMutability: 'view' },
	{ type: 'function', name: 'USDC_TOKEN', inputs: [], outputs: [{ name: '', type: 'address', internalType: 'contract IERC20' }], stateMutability: 'view' },
	{ type: 'function', name: 'borrowUsdc', inputs: [{ name: 'amountToBorrow', type: 'uint256', internalType: 'uint256' }], outputs: [], stateMutability: 'nonpayable' },
	{ type: 'function', name: 'depositCollateral', inputs: [], outputs: [], stateMutability: 'payable' },
	{
		type: 'function',
		name: 'ethCollateral',
		inputs: [{ name: '', type: 'address', internalType: 'address' }],
		outputs: [{ name: '', type: 'uint256', internalType: 'uint256' }],
		stateMutability: 'view',
	},
	{
		type: 'function',
		name: 'getCollateralValue',
		inputs: [{ name: 'user', type: 'address', internalType: 'address' }],
		outputs: [{ name: '', type: 'uint256', internalType: 'uint256' }],
		stateMutability: 'view',
	},
	{ type: 'function', name: 'getLatestPrice', inputs: [], outputs: [{ name: '', type: 'uint256', internalType: 'uint256' }], stateMutability: 'view' },
	{
		type: 'function',
		name: 'usdcBorrowed',
		inputs: [{ name: '', type: 'address', internalType: 'address' }],
		outputs: [{ name: '', type: 'uint256', internalType: 'uint256' }],
		stateMutability: 'view',
	},
	{ type: 'function', name: 'withdrawCollateral', inputs: [{ name: 'amount', type: 'uint256', internalType: 'uint256' }], outputs: [], stateMutability: 'nonpayable' },
	{
		type: 'event',
		name: 'Borrow',
		inputs: [
			{ name: 'user', type: 'address', indexed: true, internalType: 'address' },
			{ name: 'amount', type: 'uint256', indexed: false, internalType: 'uint256' },
		],
		anonymous: false,
	},
	{
		type: 'event',
		name: 'Deposit',
		inputs: [
			{ name: 'user', type: 'address', indexed: true, internalType: 'address' },
			{ name: 'amount', type: 'uint256', indexed: false, internalType: 'uint256' },
		],
		anonymous: false,
	},
	{
		type: 'event',
		name: 'Withdraw',
		inputs: [
			{ name: 'user', type: 'address', indexed: true, internalType: 'address' },
			{ name: 'amount', type: 'uint256', indexed: false, internalType: 'uint256' },
		],
		anonymous: false,
	},
] as const;
