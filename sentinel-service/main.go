package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Load Environment Variables (.env)
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️  Warning: .env file not found. Using system variables or failing.")
	}

	rpcUrl := os.Getenv("RPC_URL")
	contractAddr := os.Getenv("CONTRACT_ADDRESS")

	if rpcUrl == "" || contractAddr == "" {
		log.Fatal("❌ Error: RPC_URL and CONTRACT_ADDRESS are required in .env")
	}

	// 2. Connect to Blockchain Node
	client, err := ethclient.Dial(rpcUrl)
	if err != nil {
		log.Fatalf("❌ Fatal Error connecting to Node: %v", err)
	}
	fmt.Println("✅ Chainlink Sentinel Connected!")

	// 3. Instantiate Contract Binding
	contractAddress := common.HexToAddress(contractAddr)
	lendingContract, err := NewSimpleLending(contractAddress, client)
	if err != nil {
		log.Fatalf("❌ Failed to bind contract: %v", err)
	}

	// 4. Configure Event Subscription
	// We filter specifically for the 'Borrow' event signature
	query := ethereum.FilterQuery{
		Addresses: []common.Address{contractAddress},
		Topics: [][]common.Hash{{
			crypto.Keccak256Hash([]byte("Borrow(address,uint256)")),
		}},
	}

	logs := make(chan types.Log)
	sub, err := client.SubscribeFilterLogs(context.Background(), query, logs)
	if err != nil {
		log.Fatalf("❌ Subscription failed (Ensure you are using WebSocket): %v", err)
	}

	fmt.Printf("🛡️  Sentinel Active on: %s\n", contractAddr)
	fmt.Println("⏳ Waiting for on-chain events...")

	// 5. Event Loop
	for {
		select {
		case err := <-sub.Err():
			log.Fatal(err)
		case vLog := <-logs:
			// Parse the raw log using the generated binding
			event, err := lendingContract.ParseBorrow(vLog)
			if err != nil {
				log.Printf("⚠️ Error parsing log: %v", err)
				continue
			}

			// Format Wei to Human Readable (USDC/ETH)
			amountFloat := new(big.Float).SetInt(event.Amount)
			amountHuman := new(big.Float).Quo(amountFloat, big.NewFloat(1e18))

			// Console Alert
			fmt.Println("\n---------------------------------------------------")
			fmt.Println("🚨 RISK ALERT: NEW BORROW DETECTED")
			fmt.Printf("👤 User:   %s\n", event.User.Hex())
			fmt.Printf("💰 Value:  %.2f USDC\n", amountHuman)
			fmt.Printf("🔗 Block:  %d\n", vLog.BlockNumber)
			fmt.Printf("#️⃣ TxHash: %s\n", vLog.TxHash.Hex())
			fmt.Println("---------------------------------------------------")
		}
	}
}
