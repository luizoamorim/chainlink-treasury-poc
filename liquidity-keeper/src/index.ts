import { Connection, Keypair, LAMPORTS_PER_SOL, PublicKey } from '@solana/web3.js';
import * as fs from 'fs';
import * as os from 'os';
import * as path from 'path';
import dotenv from 'dotenv';

dotenv.config();

// --- 1. CONFIGURAÇÕES ---
// Conectar na Localnet (seu computador)
const RPC_URL = 'http://127.0.0.1:8899';
const connection = new Connection(RPC_URL, 'confirmed');

// Limites de Segurança (Business Logic)
const MIN_SOL_THRESHOLD = 500_005_000; // Se tiver menos de 500 SOL... (Alto para forçar o teste)
const REFILL_AMOUNT = 50; // ...compre mais 50 SOL.

// --- 2. CARREGAR CARTEIRA (ADMIN) ---
// Vamos usar a mesma carteira que o Anchor usa nos testes
function loadWallet(): Keypair {
	try {
		const homeDir = os.homedir();
		const keyPath = path.join(homeDir, '.config', 'solana', 'id.json');
		const secretKey = JSON.parse(fs.readFileSync(keyPath, 'utf-8'));
		return Keypair.fromSecretKey(new Uint8Array(secretKey));
	} catch (e) {
		console.error('❌ Erro: Não achei sua carteira em ~/.config/solana/id.json');
		process.exit(1);
	}
}

const adminWallet = loadWallet();

// --- 3. SIMULAÇÃO DE SWAP (A Mágica) ---
// Na Mainnet, isso chamaria a Jupiter ou Uniswap.
// Aqui, simulamos que vendemos USDC e recebemos SOL via Airdrop.
async function mockSwapUsdcForSol(destination: PublicKey, amountSol: number) {
	console.log(`   🔄 EXECUTING SWAP: Selling USDC -> Buying ${amountSol} SOL...`);

	// Simula o tempo de rede (2 segundos)
	await new Promise((r) => setTimeout(r, 2000));

	// O "Swap" na localnet é pedir dinheiro pro Faucet
	const signature = await connection.requestAirdrop(destination, amountSol * LAMPORTS_PER_SOL);

	// Esperar confirmar
	const latestBlockHash = await connection.getLatestBlockhash();
	await connection.confirmTransaction({
		blockhash: latestBlockHash.blockhash,
		lastValidBlockHeight: latestBlockHash.lastValidBlockHeight,
		signature: signature,
	});

	console.log(`   ✅ SWAP SUCCESS: Liquidity Added. Tx: ${signature.slice(0, 10)}...`);
}

// --- 4. O CÉREBRO DO ROBÔ ---
async function runGasManager() {
	try {
		console.log('---------------------------------------------------');
		console.log(`[${new Date().toLocaleTimeString()}] 🤖 Treasury Gas Monitor`);

		// A. Checar Saldo
		const balance = await connection.getBalance(adminWallet.publicKey);
		const solBalance = balance / LAMPORTS_PER_SOL;

		console.log(`   ⛽ Nível de Gas Atual: ${solBalance.toFixed(2)} SOL`);

		// B. Tomar Decisão
		if (solBalance < MIN_SOL_THRESHOLD) {
			console.log('   ⚠️ ALERTA: Nível Crítico! Risco de paralisação dos Oráculos.');
			console.log('   ⚙️ Iniciando Protocolo de Rebalanceamento...');

			// C. Agir
			await mockSwapUsdcForSol(adminWallet.publicKey, REFILL_AMOUNT);

			// D. Validar
			const newBalance = await connection.getBalance(adminWallet.publicKey);
			console.log(`   🎉 REFILL CONCLUÍDO. Novo Nível: ${(newBalance / LAMPORTS_PER_SOL).toFixed(2)} SOL`);
		} else {
			console.log('   ✅ Status: Saudável. Nenhuma ação necessária.');
		}
	} catch (error) {
		console.error('❌ Erro no Sistema:', error);
	}
}

// --- 5. INICIALIZAÇÃO ---
async function main() {
	console.log('🚀 Chainlink Treasury Bot Iniciado...');
	console.log('📡 Conectado em:', RPC_URL);
	console.log('👤 Gerenciando Node:', adminWallet.publicKey.toBase58().slice(0, 6) + '...');

	// Loop Infinito: Roda a cada 10 segundos
	runGasManager(); // Roda a primeira vez já
	setInterval(runGasManager, 10000);
}

main();
