// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package main

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// SimpleLendingMetaData contains all meta data concerning the SimpleLending contract.
var SimpleLendingMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_tokenAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_priceFeedAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"LTV\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"PRICE_FEED\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractAggregatorV3Interface\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"USDC_TOKEN\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"borrowUsdc\",\"inputs\":[{\"name\":\"amountToBorrow\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"depositCollateral\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"ethCollateral\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getCollateralValue\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getLatestPrice\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"usdcBorrowed\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdrawCollateral\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Borrow\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Deposit\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Withdraw\",\"inputs\":[{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false}]",
}

// SimpleLendingABI is the input ABI used to generate the binding from.
// Deprecated: Use SimpleLendingMetaData.ABI instead.
var SimpleLendingABI = SimpleLendingMetaData.ABI

// SimpleLending is an auto generated Go binding around an Ethereum contract.
type SimpleLending struct {
	SimpleLendingCaller     // Read-only binding to the contract
	SimpleLendingTransactor // Write-only binding to the contract
	SimpleLendingFilterer   // Log filterer for contract events
}

// SimpleLendingCaller is an auto generated read-only Go binding around an Ethereum contract.
type SimpleLendingCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SimpleLendingTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SimpleLendingTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SimpleLendingFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SimpleLendingFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SimpleLendingSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SimpleLendingSession struct {
	Contract     *SimpleLending    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SimpleLendingCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SimpleLendingCallerSession struct {
	Contract *SimpleLendingCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// SimpleLendingTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SimpleLendingTransactorSession struct {
	Contract     *SimpleLendingTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// SimpleLendingRaw is an auto generated low-level Go binding around an Ethereum contract.
type SimpleLendingRaw struct {
	Contract *SimpleLending // Generic contract binding to access the raw methods on
}

// SimpleLendingCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SimpleLendingCallerRaw struct {
	Contract *SimpleLendingCaller // Generic read-only contract binding to access the raw methods on
}

// SimpleLendingTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SimpleLendingTransactorRaw struct {
	Contract *SimpleLendingTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSimpleLending creates a new instance of SimpleLending, bound to a specific deployed contract.
func NewSimpleLending(address common.Address, backend bind.ContractBackend) (*SimpleLending, error) {
	contract, err := bindSimpleLending(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SimpleLending{SimpleLendingCaller: SimpleLendingCaller{contract: contract}, SimpleLendingTransactor: SimpleLendingTransactor{contract: contract}, SimpleLendingFilterer: SimpleLendingFilterer{contract: contract}}, nil
}

// NewSimpleLendingCaller creates a new read-only instance of SimpleLending, bound to a specific deployed contract.
func NewSimpleLendingCaller(address common.Address, caller bind.ContractCaller) (*SimpleLendingCaller, error) {
	contract, err := bindSimpleLending(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SimpleLendingCaller{contract: contract}, nil
}

// NewSimpleLendingTransactor creates a new write-only instance of SimpleLending, bound to a specific deployed contract.
func NewSimpleLendingTransactor(address common.Address, transactor bind.ContractTransactor) (*SimpleLendingTransactor, error) {
	contract, err := bindSimpleLending(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SimpleLendingTransactor{contract: contract}, nil
}

// NewSimpleLendingFilterer creates a new log filterer instance of SimpleLending, bound to a specific deployed contract.
func NewSimpleLendingFilterer(address common.Address, filterer bind.ContractFilterer) (*SimpleLendingFilterer, error) {
	contract, err := bindSimpleLending(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SimpleLendingFilterer{contract: contract}, nil
}

// bindSimpleLending binds a generic wrapper to an already deployed contract.
func bindSimpleLending(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SimpleLendingMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SimpleLending *SimpleLendingRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SimpleLending.Contract.SimpleLendingCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SimpleLending *SimpleLendingRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SimpleLending.Contract.SimpleLendingTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SimpleLending *SimpleLendingRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SimpleLending.Contract.SimpleLendingTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SimpleLending *SimpleLendingCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SimpleLending.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SimpleLending *SimpleLendingTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SimpleLending.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SimpleLending *SimpleLendingTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SimpleLending.Contract.contract.Transact(opts, method, params...)
}

// LTV is a free data retrieval call binding the contract method 0x62965d8e.
//
// Solidity: function LTV() view returns(uint256)
func (_SimpleLending *SimpleLendingCaller) LTV(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SimpleLending.contract.Call(opts, &out, "LTV")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LTV is a free data retrieval call binding the contract method 0x62965d8e.
//
// Solidity: function LTV() view returns(uint256)
func (_SimpleLending *SimpleLendingSession) LTV() (*big.Int, error) {
	return _SimpleLending.Contract.LTV(&_SimpleLending.CallOpts)
}

// LTV is a free data retrieval call binding the contract method 0x62965d8e.
//
// Solidity: function LTV() view returns(uint256)
func (_SimpleLending *SimpleLendingCallerSession) LTV() (*big.Int, error) {
	return _SimpleLending.Contract.LTV(&_SimpleLending.CallOpts)
}

// PRICEFEED is a free data retrieval call binding the contract method 0x31eb318a.
//
// Solidity: function PRICE_FEED() view returns(address)
func (_SimpleLending *SimpleLendingCaller) PRICEFEED(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SimpleLending.contract.Call(opts, &out, "PRICE_FEED")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PRICEFEED is a free data retrieval call binding the contract method 0x31eb318a.
//
// Solidity: function PRICE_FEED() view returns(address)
func (_SimpleLending *SimpleLendingSession) PRICEFEED() (common.Address, error) {
	return _SimpleLending.Contract.PRICEFEED(&_SimpleLending.CallOpts)
}

// PRICEFEED is a free data retrieval call binding the contract method 0x31eb318a.
//
// Solidity: function PRICE_FEED() view returns(address)
func (_SimpleLending *SimpleLendingCallerSession) PRICEFEED() (common.Address, error) {
	return _SimpleLending.Contract.PRICEFEED(&_SimpleLending.CallOpts)
}

// USDCTOKEN is a free data retrieval call binding the contract method 0xfa569274.
//
// Solidity: function USDC_TOKEN() view returns(address)
func (_SimpleLending *SimpleLendingCaller) USDCTOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SimpleLending.contract.Call(opts, &out, "USDC_TOKEN")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// USDCTOKEN is a free data retrieval call binding the contract method 0xfa569274.
//
// Solidity: function USDC_TOKEN() view returns(address)
func (_SimpleLending *SimpleLendingSession) USDCTOKEN() (common.Address, error) {
	return _SimpleLending.Contract.USDCTOKEN(&_SimpleLending.CallOpts)
}

// USDCTOKEN is a free data retrieval call binding the contract method 0xfa569274.
//
// Solidity: function USDC_TOKEN() view returns(address)
func (_SimpleLending *SimpleLendingCallerSession) USDCTOKEN() (common.Address, error) {
	return _SimpleLending.Contract.USDCTOKEN(&_SimpleLending.CallOpts)
}

// EthCollateral is a free data retrieval call binding the contract method 0x1c8c16fb.
//
// Solidity: function ethCollateral(address ) view returns(uint256)
func (_SimpleLending *SimpleLendingCaller) EthCollateral(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SimpleLending.contract.Call(opts, &out, "ethCollateral", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EthCollateral is a free data retrieval call binding the contract method 0x1c8c16fb.
//
// Solidity: function ethCollateral(address ) view returns(uint256)
func (_SimpleLending *SimpleLendingSession) EthCollateral(arg0 common.Address) (*big.Int, error) {
	return _SimpleLending.Contract.EthCollateral(&_SimpleLending.CallOpts, arg0)
}

// EthCollateral is a free data retrieval call binding the contract method 0x1c8c16fb.
//
// Solidity: function ethCollateral(address ) view returns(uint256)
func (_SimpleLending *SimpleLendingCallerSession) EthCollateral(arg0 common.Address) (*big.Int, error) {
	return _SimpleLending.Contract.EthCollateral(&_SimpleLending.CallOpts, arg0)
}

// GetCollateralValue is a free data retrieval call binding the contract method 0x97904e42.
//
// Solidity: function getCollateralValue(address user) view returns(uint256)
func (_SimpleLending *SimpleLendingCaller) GetCollateralValue(opts *bind.CallOpts, user common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SimpleLending.contract.Call(opts, &out, "getCollateralValue", user)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetCollateralValue is a free data retrieval call binding the contract method 0x97904e42.
//
// Solidity: function getCollateralValue(address user) view returns(uint256)
func (_SimpleLending *SimpleLendingSession) GetCollateralValue(user common.Address) (*big.Int, error) {
	return _SimpleLending.Contract.GetCollateralValue(&_SimpleLending.CallOpts, user)
}

// GetCollateralValue is a free data retrieval call binding the contract method 0x97904e42.
//
// Solidity: function getCollateralValue(address user) view returns(uint256)
func (_SimpleLending *SimpleLendingCallerSession) GetCollateralValue(user common.Address) (*big.Int, error) {
	return _SimpleLending.Contract.GetCollateralValue(&_SimpleLending.CallOpts, user)
}

// GetLatestPrice is a free data retrieval call binding the contract method 0x8e15f473.
//
// Solidity: function getLatestPrice() view returns(uint256)
func (_SimpleLending *SimpleLendingCaller) GetLatestPrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SimpleLending.contract.Call(opts, &out, "getLatestPrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLatestPrice is a free data retrieval call binding the contract method 0x8e15f473.
//
// Solidity: function getLatestPrice() view returns(uint256)
func (_SimpleLending *SimpleLendingSession) GetLatestPrice() (*big.Int, error) {
	return _SimpleLending.Contract.GetLatestPrice(&_SimpleLending.CallOpts)
}

// GetLatestPrice is a free data retrieval call binding the contract method 0x8e15f473.
//
// Solidity: function getLatestPrice() view returns(uint256)
func (_SimpleLending *SimpleLendingCallerSession) GetLatestPrice() (*big.Int, error) {
	return _SimpleLending.Contract.GetLatestPrice(&_SimpleLending.CallOpts)
}

// UsdcBorrowed is a free data retrieval call binding the contract method 0xcda0c625.
//
// Solidity: function usdcBorrowed(address ) view returns(uint256)
func (_SimpleLending *SimpleLendingCaller) UsdcBorrowed(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SimpleLending.contract.Call(opts, &out, "usdcBorrowed", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// UsdcBorrowed is a free data retrieval call binding the contract method 0xcda0c625.
//
// Solidity: function usdcBorrowed(address ) view returns(uint256)
func (_SimpleLending *SimpleLendingSession) UsdcBorrowed(arg0 common.Address) (*big.Int, error) {
	return _SimpleLending.Contract.UsdcBorrowed(&_SimpleLending.CallOpts, arg0)
}

// UsdcBorrowed is a free data retrieval call binding the contract method 0xcda0c625.
//
// Solidity: function usdcBorrowed(address ) view returns(uint256)
func (_SimpleLending *SimpleLendingCallerSession) UsdcBorrowed(arg0 common.Address) (*big.Int, error) {
	return _SimpleLending.Contract.UsdcBorrowed(&_SimpleLending.CallOpts, arg0)
}

// BorrowUsdc is a paid mutator transaction binding the contract method 0x631a20ba.
//
// Solidity: function borrowUsdc(uint256 amountToBorrow) returns()
func (_SimpleLending *SimpleLendingTransactor) BorrowUsdc(opts *bind.TransactOpts, amountToBorrow *big.Int) (*types.Transaction, error) {
	return _SimpleLending.contract.Transact(opts, "borrowUsdc", amountToBorrow)
}

// BorrowUsdc is a paid mutator transaction binding the contract method 0x631a20ba.
//
// Solidity: function borrowUsdc(uint256 amountToBorrow) returns()
func (_SimpleLending *SimpleLendingSession) BorrowUsdc(amountToBorrow *big.Int) (*types.Transaction, error) {
	return _SimpleLending.Contract.BorrowUsdc(&_SimpleLending.TransactOpts, amountToBorrow)
}

// BorrowUsdc is a paid mutator transaction binding the contract method 0x631a20ba.
//
// Solidity: function borrowUsdc(uint256 amountToBorrow) returns()
func (_SimpleLending *SimpleLendingTransactorSession) BorrowUsdc(amountToBorrow *big.Int) (*types.Transaction, error) {
	return _SimpleLending.Contract.BorrowUsdc(&_SimpleLending.TransactOpts, amountToBorrow)
}

// DepositCollateral is a paid mutator transaction binding the contract method 0x6f758140.
//
// Solidity: function depositCollateral() payable returns()
func (_SimpleLending *SimpleLendingTransactor) DepositCollateral(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SimpleLending.contract.Transact(opts, "depositCollateral")
}

// DepositCollateral is a paid mutator transaction binding the contract method 0x6f758140.
//
// Solidity: function depositCollateral() payable returns()
func (_SimpleLending *SimpleLendingSession) DepositCollateral() (*types.Transaction, error) {
	return _SimpleLending.Contract.DepositCollateral(&_SimpleLending.TransactOpts)
}

// DepositCollateral is a paid mutator transaction binding the contract method 0x6f758140.
//
// Solidity: function depositCollateral() payable returns()
func (_SimpleLending *SimpleLendingTransactorSession) DepositCollateral() (*types.Transaction, error) {
	return _SimpleLending.Contract.DepositCollateral(&_SimpleLending.TransactOpts)
}

// WithdrawCollateral is a paid mutator transaction binding the contract method 0x6112fe2e.
//
// Solidity: function withdrawCollateral(uint256 amount) returns()
func (_SimpleLending *SimpleLendingTransactor) WithdrawCollateral(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _SimpleLending.contract.Transact(opts, "withdrawCollateral", amount)
}

// WithdrawCollateral is a paid mutator transaction binding the contract method 0x6112fe2e.
//
// Solidity: function withdrawCollateral(uint256 amount) returns()
func (_SimpleLending *SimpleLendingSession) WithdrawCollateral(amount *big.Int) (*types.Transaction, error) {
	return _SimpleLending.Contract.WithdrawCollateral(&_SimpleLending.TransactOpts, amount)
}

// WithdrawCollateral is a paid mutator transaction binding the contract method 0x6112fe2e.
//
// Solidity: function withdrawCollateral(uint256 amount) returns()
func (_SimpleLending *SimpleLendingTransactorSession) WithdrawCollateral(amount *big.Int) (*types.Transaction, error) {
	return _SimpleLending.Contract.WithdrawCollateral(&_SimpleLending.TransactOpts, amount)
}

// SimpleLendingBorrowIterator is returned from FilterBorrow and is used to iterate over the raw logs and unpacked data for Borrow events raised by the SimpleLending contract.
type SimpleLendingBorrowIterator struct {
	Event *SimpleLendingBorrow // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SimpleLendingBorrowIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SimpleLendingBorrow)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SimpleLendingBorrow)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SimpleLendingBorrowIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SimpleLendingBorrowIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SimpleLendingBorrow represents a Borrow event raised by the SimpleLending contract.
type SimpleLendingBorrow struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBorrow is a free log retrieval operation binding the contract event 0xcbc04eca7e9da35cb1393a6135a199ca52e450d5e9251cbd99f7847d33a36750.
//
// Solidity: event Borrow(address indexed user, uint256 amount)
func (_SimpleLending *SimpleLendingFilterer) FilterBorrow(opts *bind.FilterOpts, user []common.Address) (*SimpleLendingBorrowIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SimpleLending.contract.FilterLogs(opts, "Borrow", userRule)
	if err != nil {
		return nil, err
	}
	return &SimpleLendingBorrowIterator{contract: _SimpleLending.contract, event: "Borrow", logs: logs, sub: sub}, nil
}

// WatchBorrow is a free log subscription operation binding the contract event 0xcbc04eca7e9da35cb1393a6135a199ca52e450d5e9251cbd99f7847d33a36750.
//
// Solidity: event Borrow(address indexed user, uint256 amount)
func (_SimpleLending *SimpleLendingFilterer) WatchBorrow(opts *bind.WatchOpts, sink chan<- *SimpleLendingBorrow, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SimpleLending.contract.WatchLogs(opts, "Borrow", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SimpleLendingBorrow)
				if err := _SimpleLending.contract.UnpackLog(event, "Borrow", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBorrow is a log parse operation binding the contract event 0xcbc04eca7e9da35cb1393a6135a199ca52e450d5e9251cbd99f7847d33a36750.
//
// Solidity: event Borrow(address indexed user, uint256 amount)
func (_SimpleLending *SimpleLendingFilterer) ParseBorrow(log types.Log) (*SimpleLendingBorrow, error) {
	event := new(SimpleLendingBorrow)
	if err := _SimpleLending.contract.UnpackLog(event, "Borrow", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SimpleLendingDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the SimpleLending contract.
type SimpleLendingDepositIterator struct {
	Event *SimpleLendingDeposit // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SimpleLendingDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SimpleLendingDeposit)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SimpleLendingDeposit)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SimpleLendingDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SimpleLendingDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SimpleLendingDeposit represents a Deposit event raised by the SimpleLending contract.
type SimpleLendingDeposit struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0xe1fffcc4923d04b559f4d29a8bfc6cda04eb5b0d3c460751c2402c5c5cc9109c.
//
// Solidity: event Deposit(address indexed user, uint256 amount)
func (_SimpleLending *SimpleLendingFilterer) FilterDeposit(opts *bind.FilterOpts, user []common.Address) (*SimpleLendingDepositIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SimpleLending.contract.FilterLogs(opts, "Deposit", userRule)
	if err != nil {
		return nil, err
	}
	return &SimpleLendingDepositIterator{contract: _SimpleLending.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0xe1fffcc4923d04b559f4d29a8bfc6cda04eb5b0d3c460751c2402c5c5cc9109c.
//
// Solidity: event Deposit(address indexed user, uint256 amount)
func (_SimpleLending *SimpleLendingFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *SimpleLendingDeposit, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SimpleLending.contract.WatchLogs(opts, "Deposit", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SimpleLendingDeposit)
				if err := _SimpleLending.contract.UnpackLog(event, "Deposit", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDeposit is a log parse operation binding the contract event 0xe1fffcc4923d04b559f4d29a8bfc6cda04eb5b0d3c460751c2402c5c5cc9109c.
//
// Solidity: event Deposit(address indexed user, uint256 amount)
func (_SimpleLending *SimpleLendingFilterer) ParseDeposit(log types.Log) (*SimpleLendingDeposit, error) {
	event := new(SimpleLendingDeposit)
	if err := _SimpleLending.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SimpleLendingWithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the SimpleLending contract.
type SimpleLendingWithdrawIterator struct {
	Event *SimpleLendingWithdraw // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SimpleLendingWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SimpleLendingWithdraw)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SimpleLendingWithdraw)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SimpleLendingWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SimpleLendingWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SimpleLendingWithdraw represents a Withdraw event raised by the SimpleLending contract.
type SimpleLendingWithdraw struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0x884edad9ce6fa2440d8a54cc123490eb96d2768479d49ff9c7366125a9424364.
//
// Solidity: event Withdraw(address indexed user, uint256 amount)
func (_SimpleLending *SimpleLendingFilterer) FilterWithdraw(opts *bind.FilterOpts, user []common.Address) (*SimpleLendingWithdrawIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SimpleLending.contract.FilterLogs(opts, "Withdraw", userRule)
	if err != nil {
		return nil, err
	}
	return &SimpleLendingWithdrawIterator{contract: _SimpleLending.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0x884edad9ce6fa2440d8a54cc123490eb96d2768479d49ff9c7366125a9424364.
//
// Solidity: event Withdraw(address indexed user, uint256 amount)
func (_SimpleLending *SimpleLendingFilterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *SimpleLendingWithdraw, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SimpleLending.contract.WatchLogs(opts, "Withdraw", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SimpleLendingWithdraw)
				if err := _SimpleLending.contract.UnpackLog(event, "Withdraw", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWithdraw is a log parse operation binding the contract event 0x884edad9ce6fa2440d8a54cc123490eb96d2768479d49ff9c7366125a9424364.
//
// Solidity: event Withdraw(address indexed user, uint256 amount)
func (_SimpleLending *SimpleLendingFilterer) ParseWithdraw(log types.Log) (*SimpleLendingWithdraw, error) {
	event := new(SimpleLendingWithdraw)
	if err := _SimpleLending.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
