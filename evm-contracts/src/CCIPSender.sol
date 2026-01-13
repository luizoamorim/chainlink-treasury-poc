// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import {IRouterClient} from "@chainlink/contracts-ccip/src/v0.8/ccip/interfaces/IRouterClient.sol";
import {Client} from "@chainlink/contracts-ccip/src/v0.8/ccip/libraries/Client.sol";
import {AggregatorV3Interface} from "@chainlink/contracts/src/v0.8/shared/interfaces/AggregatorV3Interface.sol";

/// @title Chainlink Treasury CCIP Sender
/// @notice Handles cross-chain messaging from Ethereum to other chains (e.g., Solana).
/// @dev Implements a production-ready messaging pattern with dynamic gas limits.
contract CCIPSender {
    // Chainlink Router address on Sepolia
    // Note: In a real production deployment, this should be passed in the constructor
    // to allow deploying the same code to Mainnet, Optimism, etc.
    address public immutable i_router;

    // Destination Chain ID (Solana Devnet)
    uint64 public immutable i_destinationChainSelector;

    error NotEnoughBalance(uint256 currentBalance, uint256 calculatedFees);
    
    event MessageSent(bytes32 indexed messageId, uint64 indexed destinationChainSelector, address receiver, string text, uint256 fees);

    /// @param _router The address of the Chainlink Router on this network.
    /// @param _destinationChainSelector The chain selector ID for the destination network.
    constructor(address _router, uint64 _destinationChainSelector) {
        i_router = _router;
        i_destinationChainSelector = _destinationChainSelector;
    }

    /// @notice Sends a generic text message to a smart contract on the destination chain.
    /// @param _receiver The address of the destination contract (encoded as bytes32).
    /// @param _text The string payload to be sent (e.g., "Mint 50 Tokens").
    /// @param _gasLimit The maximum gas allowed for execution on the destination chain.
    /// @return messageId The unique ID of the CCIP message.
    function sendMessage(
        bytes32 _receiver, 
        string calldata _text, 
        uint256 _gasLimit
    ) external payable returns (bytes32 messageId) {
        IRouterClient router = IRouterClient(i_router);

        // 1. Construct the CCIP Message (EVM -> Any)
        Client.EVM2AnyMessage memory evm2AnyMessage = Client.EVM2AnyMessage({
            receiver: abi.encode(_receiver),
            data: abi.encode(_text),
            tokenAmounts: new Client.EVMTokenAmount[](0),
            extraArgs: Client._argsToBytes(
                // Dynamic Gas Limit: Future-proofs the contract against logic changes on the destination
                Client.EVMExtraArgsV1({gasLimit: _gasLimit})
            ),
            feeToken: address(0) // Pay in Native Asset (ETH)
        });

        // 2. Calculate the fees required by the Router
        uint256 fees = router.getFee(i_destinationChainSelector, evm2AnyMessage);

        if (fees > address(this).balance + msg.value) {
            revert NotEnoughBalance(address(this).balance + msg.value, fees);
        }

        // 3. Send the message
        messageId = router.ccipSend{value: fees}(
            i_destinationChainSelector,
            evm2AnyMessage
        );

        emit MessageSent(messageId, i_destinationChainSelector, address(0), _text, fees);

        return messageId;
    }
    
    receive() external payable {}
}