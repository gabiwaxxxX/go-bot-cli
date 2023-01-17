// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package CopperProxyV2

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
)

// CopperProxyV2PoolConfig is an auto generated low-level Go binding around an user-defined struct.
type CopperProxyV2PoolConfig struct {
	Name              string
	Symbol            string
	Tokens            []common.Address
	Amounts           []*big.Int
	Weights           []*big.Int
	EndWeights        []*big.Int
	IsCorrectOrder    bool
	SwapFeePercentage *big.Int
	StartTime         *big.Int
	EndTime           *big.Int
}

// CopperProxyV2PoolData is an auto generated low-level Go binding around an user-defined struct.
type CopperProxyV2PoolData struct {
	Owner                common.Address
	IsCorrectOrder       bool
	FundTokenInputAmount *big.Int
}

// CopperProxyV2MetaData contains all meta data concerning the CopperProxyV2 contract.
var CopperProxyV2MetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_platformAccessFeeBPS\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_LBPFactoryAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"startTime\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"endTime\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"endWeights\",\"type\":\"uint256[]\"}],\"name\":\"GradualWeightUpdateScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"JoinedPool\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"weights\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"swapEnabledOnStart\",\"type\":\"bool\"}],\"name\":\"PoolCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"recipients\",\"type\":\"address[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"recipientShareBPS\",\"type\":\"uint256[]\"}],\"name\":\"RecipientsUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"name\":\"Skimmed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"swapEnabled\",\"type\":\"bool\"}],\"name\":\"SwapEnabledSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"feeRecipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"}],\"name\":\"TransferredFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"TransferredPoolOwnership\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"TransferredToken\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"LBPFactoryAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"VAULT\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"blockListAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"weights\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"endWeights\",\"type\":\"uint256[]\"},{\"internalType\":\"bool\",\"name\":\"isCorrectOrder\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"startTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endTime\",\"type\":\"uint256\"}],\"internalType\":\"structCopperProxyV2.PoolConfig\",\"name\":\"poolConfig\",\"type\":\"tuple\"}],\"name\":\"createLBP\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"maxBPTTokenOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isStandardFee\",\"type\":\"bool\"}],\"name\":\"exitPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getBPTTokenBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptBalance\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFeeRecipients\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"recipients\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getPoolAt\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolData\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isCorrectOrder\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"fundTokenInputAmount\",\"type\":\"uint256\"}],\"internalType\":\"structCopperProxyV2.PoolData\",\"name\":\"poolData\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPools\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"pools\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipientAddress\",\"type\":\"address\"}],\"name\":\"getRecipientShareBPS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"shareSize\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"isPool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"valid\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"platformAccessFeeBPS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"swapEnabled\",\"type\":\"bool\"}],\"name\":\"setSwapEnabled\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"}],\"name\":\"skim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferPoolOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"contractAddress\",\"type\":\"address\"}],\"name\":\"updateBlocklistAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"recipients\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"recipientShareBPS\",\"type\":\"uint256[]\"}],\"name\":\"updateRecipients\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// CopperProxyV2ABI is the input ABI used to generate the binding from.
// Deprecated: Use CopperProxyV2MetaData.ABI instead.
var CopperProxyV2ABI = CopperProxyV2MetaData.ABI

// CopperProxyV2 is an auto generated Go binding around an Ethereum contract.
type CopperProxyV2 struct {
	CopperProxyV2Caller     // Read-only binding to the contract
	CopperProxyV2Transactor // Write-only binding to the contract
	CopperProxyV2Filterer   // Log filterer for contract events
}

// CopperProxyV2Caller is an auto generated read-only Go binding around an Ethereum contract.
type CopperProxyV2Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CopperProxyV2Transactor is an auto generated write-only Go binding around an Ethereum contract.
type CopperProxyV2Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CopperProxyV2Filterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CopperProxyV2Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CopperProxyV2Session is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CopperProxyV2Session struct {
	Contract     *CopperProxyV2    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// CopperProxyV2CallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CopperProxyV2CallerSession struct {
	Contract *CopperProxyV2Caller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// CopperProxyV2TransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CopperProxyV2TransactorSession struct {
	Contract     *CopperProxyV2Transactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// CopperProxyV2Raw is an auto generated low-level Go binding around an Ethereum contract.
type CopperProxyV2Raw struct {
	Contract *CopperProxyV2 // Generic contract binding to access the raw methods on
}

// CopperProxyV2CallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CopperProxyV2CallerRaw struct {
	Contract *CopperProxyV2Caller // Generic read-only contract binding to access the raw methods on
}

// CopperProxyV2TransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CopperProxyV2TransactorRaw struct {
	Contract *CopperProxyV2Transactor // Generic write-only contract binding to access the raw methods on
}

// NewCopperProxyV2 creates a new instance of CopperProxyV2, bound to a specific deployed contract.
func NewCopperProxyV2(address common.Address, backend bind.ContractBackend) (*CopperProxyV2, error) {
	contract, err := bindCopperProxyV2(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2{CopperProxyV2Caller: CopperProxyV2Caller{contract: contract}, CopperProxyV2Transactor: CopperProxyV2Transactor{contract: contract}, CopperProxyV2Filterer: CopperProxyV2Filterer{contract: contract}}, nil
}

// NewCopperProxyV2Caller creates a new read-only instance of CopperProxyV2, bound to a specific deployed contract.
func NewCopperProxyV2Caller(address common.Address, caller bind.ContractCaller) (*CopperProxyV2Caller, error) {
	contract, err := bindCopperProxyV2(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2Caller{contract: contract}, nil
}

// NewCopperProxyV2Transactor creates a new write-only instance of CopperProxyV2, bound to a specific deployed contract.
func NewCopperProxyV2Transactor(address common.Address, transactor bind.ContractTransactor) (*CopperProxyV2Transactor, error) {
	contract, err := bindCopperProxyV2(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2Transactor{contract: contract}, nil
}

// NewCopperProxyV2Filterer creates a new log filterer instance of CopperProxyV2, bound to a specific deployed contract.
func NewCopperProxyV2Filterer(address common.Address, filterer bind.ContractFilterer) (*CopperProxyV2Filterer, error) {
	contract, err := bindCopperProxyV2(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2Filterer{contract: contract}, nil
}

// bindCopperProxyV2 binds a generic wrapper to an already deployed contract.
func bindCopperProxyV2(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := abi.JSON(strings.NewReader(CopperProxyV2ABI))
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CopperProxyV2 *CopperProxyV2Raw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CopperProxyV2.Contract.CopperProxyV2Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CopperProxyV2 *CopperProxyV2Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.CopperProxyV2Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CopperProxyV2 *CopperProxyV2Raw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.CopperProxyV2Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CopperProxyV2 *CopperProxyV2CallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CopperProxyV2.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CopperProxyV2 *CopperProxyV2TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CopperProxyV2 *CopperProxyV2TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.contract.Transact(opts, method, params...)
}

// LBPFactoryAddress is a free data retrieval call binding the contract method 0x0e7d90aa.
//
// Solidity: function LBPFactoryAddress() view returns(address)
func (_CopperProxyV2 *CopperProxyV2Caller) LBPFactoryAddress(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "LBPFactoryAddress")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LBPFactoryAddress is a free data retrieval call binding the contract method 0x0e7d90aa.
//
// Solidity: function LBPFactoryAddress() view returns(address)
func (_CopperProxyV2 *CopperProxyV2Session) LBPFactoryAddress() (common.Address, error) {
	return _CopperProxyV2.Contract.LBPFactoryAddress(&_CopperProxyV2.CallOpts)
}

// LBPFactoryAddress is a free data retrieval call binding the contract method 0x0e7d90aa.
//
// Solidity: function LBPFactoryAddress() view returns(address)
func (_CopperProxyV2 *CopperProxyV2CallerSession) LBPFactoryAddress() (common.Address, error) {
	return _CopperProxyV2.Contract.LBPFactoryAddress(&_CopperProxyV2.CallOpts)
}

// VAULT is a free data retrieval call binding the contract method 0x411557d1.
//
// Solidity: function VAULT() view returns(address)
func (_CopperProxyV2 *CopperProxyV2Caller) VAULT(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "VAULT")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// VAULT is a free data retrieval call binding the contract method 0x411557d1.
//
// Solidity: function VAULT() view returns(address)
func (_CopperProxyV2 *CopperProxyV2Session) VAULT() (common.Address, error) {
	return _CopperProxyV2.Contract.VAULT(&_CopperProxyV2.CallOpts)
}

// VAULT is a free data retrieval call binding the contract method 0x411557d1.
//
// Solidity: function VAULT() view returns(address)
func (_CopperProxyV2 *CopperProxyV2CallerSession) VAULT() (common.Address, error) {
	return _CopperProxyV2.Contract.VAULT(&_CopperProxyV2.CallOpts)
}

// BlockListAddress is a free data retrieval call binding the contract method 0xb50e9756.
//
// Solidity: function blockListAddress() view returns(address)
func (_CopperProxyV2 *CopperProxyV2Caller) BlockListAddress(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "blockListAddress")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BlockListAddress is a free data retrieval call binding the contract method 0xb50e9756.
//
// Solidity: function blockListAddress() view returns(address)
func (_CopperProxyV2 *CopperProxyV2Session) BlockListAddress() (common.Address, error) {
	return _CopperProxyV2.Contract.BlockListAddress(&_CopperProxyV2.CallOpts)
}

// BlockListAddress is a free data retrieval call binding the contract method 0xb50e9756.
//
// Solidity: function blockListAddress() view returns(address)
func (_CopperProxyV2 *CopperProxyV2CallerSession) BlockListAddress() (common.Address, error) {
	return _CopperProxyV2.Contract.BlockListAddress(&_CopperProxyV2.CallOpts)
}

// GetBPTTokenBalance is a free data retrieval call binding the contract method 0xcac626bb.
//
// Solidity: function getBPTTokenBalance(address pool) view returns(uint256 bptBalance)
func (_CopperProxyV2 *CopperProxyV2Caller) GetBPTTokenBalance(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "getBPTTokenBalance", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBPTTokenBalance is a free data retrieval call binding the contract method 0xcac626bb.
//
// Solidity: function getBPTTokenBalance(address pool) view returns(uint256 bptBalance)
func (_CopperProxyV2 *CopperProxyV2Session) GetBPTTokenBalance(pool common.Address) (*big.Int, error) {
	return _CopperProxyV2.Contract.GetBPTTokenBalance(&_CopperProxyV2.CallOpts, pool)
}

// GetBPTTokenBalance is a free data retrieval call binding the contract method 0xcac626bb.
//
// Solidity: function getBPTTokenBalance(address pool) view returns(uint256 bptBalance)
func (_CopperProxyV2 *CopperProxyV2CallerSession) GetBPTTokenBalance(pool common.Address) (*big.Int, error) {
	return _CopperProxyV2.Contract.GetBPTTokenBalance(&_CopperProxyV2.CallOpts, pool)
}

// GetFeeRecipients is a free data retrieval call binding the contract method 0x08df6923.
//
// Solidity: function getFeeRecipients() view returns(address[] recipients)
func (_CopperProxyV2 *CopperProxyV2Caller) GetFeeRecipients(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "getFeeRecipients")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetFeeRecipients is a free data retrieval call binding the contract method 0x08df6923.
//
// Solidity: function getFeeRecipients() view returns(address[] recipients)
func (_CopperProxyV2 *CopperProxyV2Session) GetFeeRecipients() ([]common.Address, error) {
	return _CopperProxyV2.Contract.GetFeeRecipients(&_CopperProxyV2.CallOpts)
}

// GetFeeRecipients is a free data retrieval call binding the contract method 0x08df6923.
//
// Solidity: function getFeeRecipients() view returns(address[] recipients)
func (_CopperProxyV2 *CopperProxyV2CallerSession) GetFeeRecipients() ([]common.Address, error) {
	return _CopperProxyV2.Contract.GetFeeRecipients(&_CopperProxyV2.CallOpts)
}

// GetPoolAt is a free data retrieval call binding the contract method 0x05ea2183.
//
// Solidity: function getPoolAt(uint256 index) view returns(address pool)
func (_CopperProxyV2 *CopperProxyV2Caller) GetPoolAt(opts *bind.CallOpts, index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "getPoolAt", index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPoolAt is a free data retrieval call binding the contract method 0x05ea2183.
//
// Solidity: function getPoolAt(uint256 index) view returns(address pool)
func (_CopperProxyV2 *CopperProxyV2Session) GetPoolAt(index *big.Int) (common.Address, error) {
	return _CopperProxyV2.Contract.GetPoolAt(&_CopperProxyV2.CallOpts, index)
}

// GetPoolAt is a free data retrieval call binding the contract method 0x05ea2183.
//
// Solidity: function getPoolAt(uint256 index) view returns(address pool)
func (_CopperProxyV2 *CopperProxyV2CallerSession) GetPoolAt(index *big.Int) (common.Address, error) {
	return _CopperProxyV2.Contract.GetPoolAt(&_CopperProxyV2.CallOpts, index)
}

// GetPoolData is a free data retrieval call binding the contract method 0x13d21cdf.
//
// Solidity: function getPoolData(address pool) view returns((address,bool,uint256) poolData)
func (_CopperProxyV2 *CopperProxyV2Caller) GetPoolData(opts *bind.CallOpts, pool common.Address) (CopperProxyV2PoolData, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "getPoolData", pool)

	if err != nil {
		return *new(CopperProxyV2PoolData), err
	}

	out0 := *abi.ConvertType(out[0], new(CopperProxyV2PoolData)).(*CopperProxyV2PoolData)

	return out0, err

}

// GetPoolData is a free data retrieval call binding the contract method 0x13d21cdf.
//
// Solidity: function getPoolData(address pool) view returns((address,bool,uint256) poolData)
func (_CopperProxyV2 *CopperProxyV2Session) GetPoolData(pool common.Address) (CopperProxyV2PoolData, error) {
	return _CopperProxyV2.Contract.GetPoolData(&_CopperProxyV2.CallOpts, pool)
}

// GetPoolData is a free data retrieval call binding the contract method 0x13d21cdf.
//
// Solidity: function getPoolData(address pool) view returns((address,bool,uint256) poolData)
func (_CopperProxyV2 *CopperProxyV2CallerSession) GetPoolData(pool common.Address) (CopperProxyV2PoolData, error) {
	return _CopperProxyV2.Contract.GetPoolData(&_CopperProxyV2.CallOpts, pool)
}

// GetPools is a free data retrieval call binding the contract method 0x673a2a1f.
//
// Solidity: function getPools() view returns(address[] pools)
func (_CopperProxyV2 *CopperProxyV2Caller) GetPools(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "getPools")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetPools is a free data retrieval call binding the contract method 0x673a2a1f.
//
// Solidity: function getPools() view returns(address[] pools)
func (_CopperProxyV2 *CopperProxyV2Session) GetPools() ([]common.Address, error) {
	return _CopperProxyV2.Contract.GetPools(&_CopperProxyV2.CallOpts)
}

// GetPools is a free data retrieval call binding the contract method 0x673a2a1f.
//
// Solidity: function getPools() view returns(address[] pools)
func (_CopperProxyV2 *CopperProxyV2CallerSession) GetPools() ([]common.Address, error) {
	return _CopperProxyV2.Contract.GetPools(&_CopperProxyV2.CallOpts)
}

// GetRecipientShareBPS is a free data retrieval call binding the contract method 0x9c26bb2a.
//
// Solidity: function getRecipientShareBPS(address recipientAddress) view returns(uint256 shareSize)
func (_CopperProxyV2 *CopperProxyV2Caller) GetRecipientShareBPS(opts *bind.CallOpts, recipientAddress common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "getRecipientShareBPS", recipientAddress)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRecipientShareBPS is a free data retrieval call binding the contract method 0x9c26bb2a.
//
// Solidity: function getRecipientShareBPS(address recipientAddress) view returns(uint256 shareSize)
func (_CopperProxyV2 *CopperProxyV2Session) GetRecipientShareBPS(recipientAddress common.Address) (*big.Int, error) {
	return _CopperProxyV2.Contract.GetRecipientShareBPS(&_CopperProxyV2.CallOpts, recipientAddress)
}

// GetRecipientShareBPS is a free data retrieval call binding the contract method 0x9c26bb2a.
//
// Solidity: function getRecipientShareBPS(address recipientAddress) view returns(uint256 shareSize)
func (_CopperProxyV2 *CopperProxyV2CallerSession) GetRecipientShareBPS(recipientAddress common.Address) (*big.Int, error) {
	return _CopperProxyV2.Contract.GetRecipientShareBPS(&_CopperProxyV2.CallOpts, recipientAddress)
}

// IsPool is a free data retrieval call binding the contract method 0x5b16ebb7.
//
// Solidity: function isPool(address pool) view returns(bool valid)
func (_CopperProxyV2 *CopperProxyV2Caller) IsPool(opts *bind.CallOpts, pool common.Address) (bool, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "isPool", pool)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPool is a free data retrieval call binding the contract method 0x5b16ebb7.
//
// Solidity: function isPool(address pool) view returns(bool valid)
func (_CopperProxyV2 *CopperProxyV2Session) IsPool(pool common.Address) (bool, error) {
	return _CopperProxyV2.Contract.IsPool(&_CopperProxyV2.CallOpts, pool)
}

// IsPool is a free data retrieval call binding the contract method 0x5b16ebb7.
//
// Solidity: function isPool(address pool) view returns(bool valid)
func (_CopperProxyV2 *CopperProxyV2CallerSession) IsPool(pool common.Address) (bool, error) {
	return _CopperProxyV2.Contract.IsPool(&_CopperProxyV2.CallOpts, pool)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CopperProxyV2 *CopperProxyV2Caller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CopperProxyV2 *CopperProxyV2Session) Owner() (common.Address, error) {
	return _CopperProxyV2.Contract.Owner(&_CopperProxyV2.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CopperProxyV2 *CopperProxyV2CallerSession) Owner() (common.Address, error) {
	return _CopperProxyV2.Contract.Owner(&_CopperProxyV2.CallOpts)
}

// PlatformAccessFeeBPS is a free data retrieval call binding the contract method 0x75ac3cb0.
//
// Solidity: function platformAccessFeeBPS() view returns(uint256)
func (_CopperProxyV2 *CopperProxyV2Caller) PlatformAccessFeeBPS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "platformAccessFeeBPS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PlatformAccessFeeBPS is a free data retrieval call binding the contract method 0x75ac3cb0.
//
// Solidity: function platformAccessFeeBPS() view returns(uint256)
func (_CopperProxyV2 *CopperProxyV2Session) PlatformAccessFeeBPS() (*big.Int, error) {
	return _CopperProxyV2.Contract.PlatformAccessFeeBPS(&_CopperProxyV2.CallOpts)
}

// PlatformAccessFeeBPS is a free data retrieval call binding the contract method 0x75ac3cb0.
//
// Solidity: function platformAccessFeeBPS() view returns(uint256)
func (_CopperProxyV2 *CopperProxyV2CallerSession) PlatformAccessFeeBPS() (*big.Int, error) {
	return _CopperProxyV2.Contract.PlatformAccessFeeBPS(&_CopperProxyV2.CallOpts)
}

// PoolCount is a free data retrieval call binding the contract method 0xf525cb68.
//
// Solidity: function poolCount() view returns(uint256 count)
func (_CopperProxyV2 *CopperProxyV2Caller) PoolCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CopperProxyV2.contract.Call(opts, &out, "poolCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolCount is a free data retrieval call binding the contract method 0xf525cb68.
//
// Solidity: function poolCount() view returns(uint256 count)
func (_CopperProxyV2 *CopperProxyV2Session) PoolCount() (*big.Int, error) {
	return _CopperProxyV2.Contract.PoolCount(&_CopperProxyV2.CallOpts)
}

// PoolCount is a free data retrieval call binding the contract method 0xf525cb68.
//
// Solidity: function poolCount() view returns(uint256 count)
func (_CopperProxyV2 *CopperProxyV2CallerSession) PoolCount() (*big.Int, error) {
	return _CopperProxyV2.Contract.PoolCount(&_CopperProxyV2.CallOpts)
}

// CreateLBP is a paid mutator transaction binding the contract method 0x0a511760.
//
// Solidity: function createLBP((string,string,address[],uint256[],uint256[],uint256[],bool,uint256,uint256,uint256) poolConfig) returns(address)
func (_CopperProxyV2 *CopperProxyV2Transactor) CreateLBP(opts *bind.TransactOpts, poolConfig CopperProxyV2PoolConfig) (*types.Transaction, error) {
	return _CopperProxyV2.contract.Transact(opts, "createLBP", poolConfig)
}

// CreateLBP is a paid mutator transaction binding the contract method 0x0a511760.
//
// Solidity: function createLBP((string,string,address[],uint256[],uint256[],uint256[],bool,uint256,uint256,uint256) poolConfig) returns(address)
func (_CopperProxyV2 *CopperProxyV2Session) CreateLBP(poolConfig CopperProxyV2PoolConfig) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.CreateLBP(&_CopperProxyV2.TransactOpts, poolConfig)
}

// CreateLBP is a paid mutator transaction binding the contract method 0x0a511760.
//
// Solidity: function createLBP((string,string,address[],uint256[],uint256[],uint256[],bool,uint256,uint256,uint256) poolConfig) returns(address)
func (_CopperProxyV2 *CopperProxyV2TransactorSession) CreateLBP(poolConfig CopperProxyV2PoolConfig) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.CreateLBP(&_CopperProxyV2.TransactOpts, poolConfig)
}

// ExitPool is a paid mutator transaction binding the contract method 0xef910a5b.
//
// Solidity: function exitPool(address pool, uint256 maxBPTTokenOut, bool isStandardFee) returns()
func (_CopperProxyV2 *CopperProxyV2Transactor) ExitPool(opts *bind.TransactOpts, pool common.Address, maxBPTTokenOut *big.Int, isStandardFee bool) (*types.Transaction, error) {
	return _CopperProxyV2.contract.Transact(opts, "exitPool", pool, maxBPTTokenOut, isStandardFee)
}

// ExitPool is a paid mutator transaction binding the contract method 0xef910a5b.
//
// Solidity: function exitPool(address pool, uint256 maxBPTTokenOut, bool isStandardFee) returns()
func (_CopperProxyV2 *CopperProxyV2Session) ExitPool(pool common.Address, maxBPTTokenOut *big.Int, isStandardFee bool) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.ExitPool(&_CopperProxyV2.TransactOpts, pool, maxBPTTokenOut, isStandardFee)
}

// ExitPool is a paid mutator transaction binding the contract method 0xef910a5b.
//
// Solidity: function exitPool(address pool, uint256 maxBPTTokenOut, bool isStandardFee) returns()
func (_CopperProxyV2 *CopperProxyV2TransactorSession) ExitPool(pool common.Address, maxBPTTokenOut *big.Int, isStandardFee bool) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.ExitPool(&_CopperProxyV2.TransactOpts, pool, maxBPTTokenOut, isStandardFee)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_CopperProxyV2 *CopperProxyV2Transactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CopperProxyV2.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_CopperProxyV2 *CopperProxyV2Session) RenounceOwnership() (*types.Transaction, error) {
	return _CopperProxyV2.Contract.RenounceOwnership(&_CopperProxyV2.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_CopperProxyV2 *CopperProxyV2TransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _CopperProxyV2.Contract.RenounceOwnership(&_CopperProxyV2.TransactOpts)
}

// SetSwapEnabled is a paid mutator transaction binding the contract method 0x51d48cea.
//
// Solidity: function setSwapEnabled(address pool, bool swapEnabled) returns()
func (_CopperProxyV2 *CopperProxyV2Transactor) SetSwapEnabled(opts *bind.TransactOpts, pool common.Address, swapEnabled bool) (*types.Transaction, error) {
	return _CopperProxyV2.contract.Transact(opts, "setSwapEnabled", pool, swapEnabled)
}

// SetSwapEnabled is a paid mutator transaction binding the contract method 0x51d48cea.
//
// Solidity: function setSwapEnabled(address pool, bool swapEnabled) returns()
func (_CopperProxyV2 *CopperProxyV2Session) SetSwapEnabled(pool common.Address, swapEnabled bool) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.SetSwapEnabled(&_CopperProxyV2.TransactOpts, pool, swapEnabled)
}

// SetSwapEnabled is a paid mutator transaction binding the contract method 0x51d48cea.
//
// Solidity: function setSwapEnabled(address pool, bool swapEnabled) returns()
func (_CopperProxyV2 *CopperProxyV2TransactorSession) SetSwapEnabled(pool common.Address, swapEnabled bool) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.SetSwapEnabled(&_CopperProxyV2.TransactOpts, pool, swapEnabled)
}

// Skim is a paid mutator transaction binding the contract method 0x712b772f.
//
// Solidity: function skim(address token, address recipient) returns()
func (_CopperProxyV2 *CopperProxyV2Transactor) Skim(opts *bind.TransactOpts, token common.Address, recipient common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.contract.Transact(opts, "skim", token, recipient)
}

// Skim is a paid mutator transaction binding the contract method 0x712b772f.
//
// Solidity: function skim(address token, address recipient) returns()
func (_CopperProxyV2 *CopperProxyV2Session) Skim(token common.Address, recipient common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.Skim(&_CopperProxyV2.TransactOpts, token, recipient)
}

// Skim is a paid mutator transaction binding the contract method 0x712b772f.
//
// Solidity: function skim(address token, address recipient) returns()
func (_CopperProxyV2 *CopperProxyV2TransactorSession) Skim(token common.Address, recipient common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.Skim(&_CopperProxyV2.TransactOpts, token, recipient)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CopperProxyV2 *CopperProxyV2Transactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CopperProxyV2 *CopperProxyV2Session) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.TransferOwnership(&_CopperProxyV2.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CopperProxyV2 *CopperProxyV2TransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.TransferOwnership(&_CopperProxyV2.TransactOpts, newOwner)
}

// TransferPoolOwnership is a paid mutator transaction binding the contract method 0xee9ee0e4.
//
// Solidity: function transferPoolOwnership(address pool, address newOwner) returns()
func (_CopperProxyV2 *CopperProxyV2Transactor) TransferPoolOwnership(opts *bind.TransactOpts, pool common.Address, newOwner common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.contract.Transact(opts, "transferPoolOwnership", pool, newOwner)
}

// TransferPoolOwnership is a paid mutator transaction binding the contract method 0xee9ee0e4.
//
// Solidity: function transferPoolOwnership(address pool, address newOwner) returns()
func (_CopperProxyV2 *CopperProxyV2Session) TransferPoolOwnership(pool common.Address, newOwner common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.TransferPoolOwnership(&_CopperProxyV2.TransactOpts, pool, newOwner)
}

// TransferPoolOwnership is a paid mutator transaction binding the contract method 0xee9ee0e4.
//
// Solidity: function transferPoolOwnership(address pool, address newOwner) returns()
func (_CopperProxyV2 *CopperProxyV2TransactorSession) TransferPoolOwnership(pool common.Address, newOwner common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.TransferPoolOwnership(&_CopperProxyV2.TransactOpts, pool, newOwner)
}

// UpdateBlocklistAddress is a paid mutator transaction binding the contract method 0xf1279b74.
//
// Solidity: function updateBlocklistAddress(address contractAddress) returns()
func (_CopperProxyV2 *CopperProxyV2Transactor) UpdateBlocklistAddress(opts *bind.TransactOpts, contractAddress common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.contract.Transact(opts, "updateBlocklistAddress", contractAddress)
}

// UpdateBlocklistAddress is a paid mutator transaction binding the contract method 0xf1279b74.
//
// Solidity: function updateBlocklistAddress(address contractAddress) returns()
func (_CopperProxyV2 *CopperProxyV2Session) UpdateBlocklistAddress(contractAddress common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.UpdateBlocklistAddress(&_CopperProxyV2.TransactOpts, contractAddress)
}

// UpdateBlocklistAddress is a paid mutator transaction binding the contract method 0xf1279b74.
//
// Solidity: function updateBlocklistAddress(address contractAddress) returns()
func (_CopperProxyV2 *CopperProxyV2TransactorSession) UpdateBlocklistAddress(contractAddress common.Address) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.UpdateBlocklistAddress(&_CopperProxyV2.TransactOpts, contractAddress)
}

// UpdateRecipients is a paid mutator transaction binding the contract method 0x1073ecd2.
//
// Solidity: function updateRecipients(address[] recipients, uint256[] recipientShareBPS) returns()
func (_CopperProxyV2 *CopperProxyV2Transactor) UpdateRecipients(opts *bind.TransactOpts, recipients []common.Address, recipientShareBPS []*big.Int) (*types.Transaction, error) {
	return _CopperProxyV2.contract.Transact(opts, "updateRecipients", recipients, recipientShareBPS)
}

// UpdateRecipients is a paid mutator transaction binding the contract method 0x1073ecd2.
//
// Solidity: function updateRecipients(address[] recipients, uint256[] recipientShareBPS) returns()
func (_CopperProxyV2 *CopperProxyV2Session) UpdateRecipients(recipients []common.Address, recipientShareBPS []*big.Int) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.UpdateRecipients(&_CopperProxyV2.TransactOpts, recipients, recipientShareBPS)
}

// UpdateRecipients is a paid mutator transaction binding the contract method 0x1073ecd2.
//
// Solidity: function updateRecipients(address[] recipients, uint256[] recipientShareBPS) returns()
func (_CopperProxyV2 *CopperProxyV2TransactorSession) UpdateRecipients(recipients []common.Address, recipientShareBPS []*big.Int) (*types.Transaction, error) {
	return _CopperProxyV2.Contract.UpdateRecipients(&_CopperProxyV2.TransactOpts, recipients, recipientShareBPS)
}

// CopperProxyV2GradualWeightUpdateScheduledIterator is returned from FilterGradualWeightUpdateScheduled and is used to iterate over the raw logs and unpacked data for GradualWeightUpdateScheduled events raised by the CopperProxyV2 contract.
type CopperProxyV2GradualWeightUpdateScheduledIterator struct {
	Event *CopperProxyV2GradualWeightUpdateScheduled // Event containing the contract specifics and raw log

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
func (it *CopperProxyV2GradualWeightUpdateScheduledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CopperProxyV2GradualWeightUpdateScheduled)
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
		it.Event = new(CopperProxyV2GradualWeightUpdateScheduled)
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
func (it *CopperProxyV2GradualWeightUpdateScheduledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CopperProxyV2GradualWeightUpdateScheduledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CopperProxyV2GradualWeightUpdateScheduled represents a GradualWeightUpdateScheduled event raised by the CopperProxyV2 contract.
type CopperProxyV2GradualWeightUpdateScheduled struct {
	Pool       common.Address
	StartTime  *big.Int
	EndTime    *big.Int
	EndWeights []*big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterGradualWeightUpdateScheduled is a free log retrieval operation binding the contract event 0x5b604c3eb0508fc702242270d353c7673f02b609e03862e244766785e39c278c.
//
// Solidity: event GradualWeightUpdateScheduled(address indexed pool, uint256 startTime, uint256 endTime, uint256[] endWeights)
func (_CopperProxyV2 *CopperProxyV2Filterer) FilterGradualWeightUpdateScheduled(opts *bind.FilterOpts, pool []common.Address) (*CopperProxyV2GradualWeightUpdateScheduledIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.FilterLogs(opts, "GradualWeightUpdateScheduled", poolRule)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2GradualWeightUpdateScheduledIterator{contract: _CopperProxyV2.contract, event: "GradualWeightUpdateScheduled", logs: logs, sub: sub}, nil
}

// WatchGradualWeightUpdateScheduled is a free log subscription operation binding the contract event 0x5b604c3eb0508fc702242270d353c7673f02b609e03862e244766785e39c278c.
//
// Solidity: event GradualWeightUpdateScheduled(address indexed pool, uint256 startTime, uint256 endTime, uint256[] endWeights)
func (_CopperProxyV2 *CopperProxyV2Filterer) WatchGradualWeightUpdateScheduled(opts *bind.WatchOpts, sink chan<- *CopperProxyV2GradualWeightUpdateScheduled, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.WatchLogs(opts, "GradualWeightUpdateScheduled", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CopperProxyV2GradualWeightUpdateScheduled)
				if err := _CopperProxyV2.contract.UnpackLog(event, "GradualWeightUpdateScheduled", log); err != nil {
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

// ParseGradualWeightUpdateScheduled is a log parse operation binding the contract event 0x5b604c3eb0508fc702242270d353c7673f02b609e03862e244766785e39c278c.
//
// Solidity: event GradualWeightUpdateScheduled(address indexed pool, uint256 startTime, uint256 endTime, uint256[] endWeights)
func (_CopperProxyV2 *CopperProxyV2Filterer) ParseGradualWeightUpdateScheduled(log types.Log) (*CopperProxyV2GradualWeightUpdateScheduled, error) {
	event := new(CopperProxyV2GradualWeightUpdateScheduled)
	if err := _CopperProxyV2.contract.UnpackLog(event, "GradualWeightUpdateScheduled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CopperProxyV2JoinedPoolIterator is returned from FilterJoinedPool and is used to iterate over the raw logs and unpacked data for JoinedPool events raised by the CopperProxyV2 contract.
type CopperProxyV2JoinedPoolIterator struct {
	Event *CopperProxyV2JoinedPool // Event containing the contract specifics and raw log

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
func (it *CopperProxyV2JoinedPoolIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CopperProxyV2JoinedPool)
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
		it.Event = new(CopperProxyV2JoinedPool)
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
func (it *CopperProxyV2JoinedPoolIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CopperProxyV2JoinedPoolIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CopperProxyV2JoinedPool represents a JoinedPool event raised by the CopperProxyV2 contract.
type CopperProxyV2JoinedPool struct {
	Pool     common.Address
	Tokens   []common.Address
	Amounts  []*big.Int
	UserData []byte
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterJoinedPool is a free log retrieval operation binding the contract event 0x5dcdc6c8b7b09c26d0c867e99f2b7389b69d982aa8f10b1373f84667a8f58b35.
//
// Solidity: event JoinedPool(address indexed pool, address[] tokens, uint256[] amounts, bytes userData)
func (_CopperProxyV2 *CopperProxyV2Filterer) FilterJoinedPool(opts *bind.FilterOpts, pool []common.Address) (*CopperProxyV2JoinedPoolIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.FilterLogs(opts, "JoinedPool", poolRule)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2JoinedPoolIterator{contract: _CopperProxyV2.contract, event: "JoinedPool", logs: logs, sub: sub}, nil
}

// WatchJoinedPool is a free log subscription operation binding the contract event 0x5dcdc6c8b7b09c26d0c867e99f2b7389b69d982aa8f10b1373f84667a8f58b35.
//
// Solidity: event JoinedPool(address indexed pool, address[] tokens, uint256[] amounts, bytes userData)
func (_CopperProxyV2 *CopperProxyV2Filterer) WatchJoinedPool(opts *bind.WatchOpts, sink chan<- *CopperProxyV2JoinedPool, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.WatchLogs(opts, "JoinedPool", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CopperProxyV2JoinedPool)
				if err := _CopperProxyV2.contract.UnpackLog(event, "JoinedPool", log); err != nil {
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

// ParseJoinedPool is a log parse operation binding the contract event 0x5dcdc6c8b7b09c26d0c867e99f2b7389b69d982aa8f10b1373f84667a8f58b35.
//
// Solidity: event JoinedPool(address indexed pool, address[] tokens, uint256[] amounts, bytes userData)
func (_CopperProxyV2 *CopperProxyV2Filterer) ParseJoinedPool(log types.Log) (*CopperProxyV2JoinedPool, error) {
	event := new(CopperProxyV2JoinedPool)
	if err := _CopperProxyV2.contract.UnpackLog(event, "JoinedPool", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CopperProxyV2OwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the CopperProxyV2 contract.
type CopperProxyV2OwnershipTransferredIterator struct {
	Event *CopperProxyV2OwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *CopperProxyV2OwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CopperProxyV2OwnershipTransferred)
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
		it.Event = new(CopperProxyV2OwnershipTransferred)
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
func (it *CopperProxyV2OwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CopperProxyV2OwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CopperProxyV2OwnershipTransferred represents a OwnershipTransferred event raised by the CopperProxyV2 contract.
type CopperProxyV2OwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_CopperProxyV2 *CopperProxyV2Filterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*CopperProxyV2OwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CopperProxyV2.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2OwnershipTransferredIterator{contract: _CopperProxyV2.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_CopperProxyV2 *CopperProxyV2Filterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *CopperProxyV2OwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CopperProxyV2.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CopperProxyV2OwnershipTransferred)
				if err := _CopperProxyV2.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_CopperProxyV2 *CopperProxyV2Filterer) ParseOwnershipTransferred(log types.Log) (*CopperProxyV2OwnershipTransferred, error) {
	event := new(CopperProxyV2OwnershipTransferred)
	if err := _CopperProxyV2.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CopperProxyV2PoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the CopperProxyV2 contract.
type CopperProxyV2PoolCreatedIterator struct {
	Event *CopperProxyV2PoolCreated // Event containing the contract specifics and raw log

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
func (it *CopperProxyV2PoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CopperProxyV2PoolCreated)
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
		it.Event = new(CopperProxyV2PoolCreated)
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
func (it *CopperProxyV2PoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CopperProxyV2PoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CopperProxyV2PoolCreated represents a PoolCreated event raised by the CopperProxyV2 contract.
type CopperProxyV2PoolCreated struct {
	Pool               common.Address
	PoolId             [32]byte
	Name               string
	Symbol             string
	Tokens             []common.Address
	Weights            []*big.Int
	SwapFeePercentage  *big.Int
	Owner              common.Address
	SwapEnabledOnStart bool
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0x2b416ce78f01c3304331a3a35005ee09bfb64c878f2be9849fc9909101bc61ac.
//
// Solidity: event PoolCreated(address indexed pool, bytes32 poolId, string name, string symbol, address[] tokens, uint256[] weights, uint256 swapFeePercentage, address owner, bool swapEnabledOnStart)
func (_CopperProxyV2 *CopperProxyV2Filterer) FilterPoolCreated(opts *bind.FilterOpts, pool []common.Address) (*CopperProxyV2PoolCreatedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.FilterLogs(opts, "PoolCreated", poolRule)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2PoolCreatedIterator{contract: _CopperProxyV2.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0x2b416ce78f01c3304331a3a35005ee09bfb64c878f2be9849fc9909101bc61ac.
//
// Solidity: event PoolCreated(address indexed pool, bytes32 poolId, string name, string symbol, address[] tokens, uint256[] weights, uint256 swapFeePercentage, address owner, bool swapEnabledOnStart)
func (_CopperProxyV2 *CopperProxyV2Filterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *CopperProxyV2PoolCreated, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.WatchLogs(opts, "PoolCreated", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CopperProxyV2PoolCreated)
				if err := _CopperProxyV2.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0x2b416ce78f01c3304331a3a35005ee09bfb64c878f2be9849fc9909101bc61ac.
//
// Solidity: event PoolCreated(address indexed pool, bytes32 poolId, string name, string symbol, address[] tokens, uint256[] weights, uint256 swapFeePercentage, address owner, bool swapEnabledOnStart)
func (_CopperProxyV2 *CopperProxyV2Filterer) ParsePoolCreated(log types.Log) (*CopperProxyV2PoolCreated, error) {
	event := new(CopperProxyV2PoolCreated)
	if err := _CopperProxyV2.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CopperProxyV2RecipientsUpdatedIterator is returned from FilterRecipientsUpdated and is used to iterate over the raw logs and unpacked data for RecipientsUpdated events raised by the CopperProxyV2 contract.
type CopperProxyV2RecipientsUpdatedIterator struct {
	Event *CopperProxyV2RecipientsUpdated // Event containing the contract specifics and raw log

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
func (it *CopperProxyV2RecipientsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CopperProxyV2RecipientsUpdated)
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
		it.Event = new(CopperProxyV2RecipientsUpdated)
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
func (it *CopperProxyV2RecipientsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CopperProxyV2RecipientsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CopperProxyV2RecipientsUpdated represents a RecipientsUpdated event raised by the CopperProxyV2 contract.
type CopperProxyV2RecipientsUpdated struct {
	Recipients        []common.Address
	RecipientShareBPS []*big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRecipientsUpdated is a free log retrieval operation binding the contract event 0x8c9f152d7c0d7400a8b012ae741ccf50d62ac36f2828130d4b8b2c16dc8be0fd.
//
// Solidity: event RecipientsUpdated(address[] recipients, uint256[] recipientShareBPS)
func (_CopperProxyV2 *CopperProxyV2Filterer) FilterRecipientsUpdated(opts *bind.FilterOpts) (*CopperProxyV2RecipientsUpdatedIterator, error) {

	logs, sub, err := _CopperProxyV2.contract.FilterLogs(opts, "RecipientsUpdated")
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2RecipientsUpdatedIterator{contract: _CopperProxyV2.contract, event: "RecipientsUpdated", logs: logs, sub: sub}, nil
}

// WatchRecipientsUpdated is a free log subscription operation binding the contract event 0x8c9f152d7c0d7400a8b012ae741ccf50d62ac36f2828130d4b8b2c16dc8be0fd.
//
// Solidity: event RecipientsUpdated(address[] recipients, uint256[] recipientShareBPS)
func (_CopperProxyV2 *CopperProxyV2Filterer) WatchRecipientsUpdated(opts *bind.WatchOpts, sink chan<- *CopperProxyV2RecipientsUpdated) (event.Subscription, error) {

	logs, sub, err := _CopperProxyV2.contract.WatchLogs(opts, "RecipientsUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CopperProxyV2RecipientsUpdated)
				if err := _CopperProxyV2.contract.UnpackLog(event, "RecipientsUpdated", log); err != nil {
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

// ParseRecipientsUpdated is a log parse operation binding the contract event 0x8c9f152d7c0d7400a8b012ae741ccf50d62ac36f2828130d4b8b2c16dc8be0fd.
//
// Solidity: event RecipientsUpdated(address[] recipients, uint256[] recipientShareBPS)
func (_CopperProxyV2 *CopperProxyV2Filterer) ParseRecipientsUpdated(log types.Log) (*CopperProxyV2RecipientsUpdated, error) {
	event := new(CopperProxyV2RecipientsUpdated)
	if err := _CopperProxyV2.contract.UnpackLog(event, "RecipientsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CopperProxyV2SkimmedIterator is returned from FilterSkimmed and is used to iterate over the raw logs and unpacked data for Skimmed events raised by the CopperProxyV2 contract.
type CopperProxyV2SkimmedIterator struct {
	Event *CopperProxyV2Skimmed // Event containing the contract specifics and raw log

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
func (it *CopperProxyV2SkimmedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CopperProxyV2Skimmed)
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
		it.Event = new(CopperProxyV2Skimmed)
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
func (it *CopperProxyV2SkimmedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CopperProxyV2SkimmedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CopperProxyV2Skimmed represents a Skimmed event raised by the CopperProxyV2 contract.
type CopperProxyV2Skimmed struct {
	Token   common.Address
	To      common.Address
	Balance *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterSkimmed is a free log retrieval operation binding the contract event 0x0cfb7d414a57e3fd35da9f4b61341e65026c225646228ba0262d9264f541c32e.
//
// Solidity: event Skimmed(address token, address to, uint256 balance)
func (_CopperProxyV2 *CopperProxyV2Filterer) FilterSkimmed(opts *bind.FilterOpts) (*CopperProxyV2SkimmedIterator, error) {

	logs, sub, err := _CopperProxyV2.contract.FilterLogs(opts, "Skimmed")
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2SkimmedIterator{contract: _CopperProxyV2.contract, event: "Skimmed", logs: logs, sub: sub}, nil
}

// WatchSkimmed is a free log subscription operation binding the contract event 0x0cfb7d414a57e3fd35da9f4b61341e65026c225646228ba0262d9264f541c32e.
//
// Solidity: event Skimmed(address token, address to, uint256 balance)
func (_CopperProxyV2 *CopperProxyV2Filterer) WatchSkimmed(opts *bind.WatchOpts, sink chan<- *CopperProxyV2Skimmed) (event.Subscription, error) {

	logs, sub, err := _CopperProxyV2.contract.WatchLogs(opts, "Skimmed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CopperProxyV2Skimmed)
				if err := _CopperProxyV2.contract.UnpackLog(event, "Skimmed", log); err != nil {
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

// ParseSkimmed is a log parse operation binding the contract event 0x0cfb7d414a57e3fd35da9f4b61341e65026c225646228ba0262d9264f541c32e.
//
// Solidity: event Skimmed(address token, address to, uint256 balance)
func (_CopperProxyV2 *CopperProxyV2Filterer) ParseSkimmed(log types.Log) (*CopperProxyV2Skimmed, error) {
	event := new(CopperProxyV2Skimmed)
	if err := _CopperProxyV2.contract.UnpackLog(event, "Skimmed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CopperProxyV2SwapEnabledSetIterator is returned from FilterSwapEnabledSet and is used to iterate over the raw logs and unpacked data for SwapEnabledSet events raised by the CopperProxyV2 contract.
type CopperProxyV2SwapEnabledSetIterator struct {
	Event *CopperProxyV2SwapEnabledSet // Event containing the contract specifics and raw log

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
func (it *CopperProxyV2SwapEnabledSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CopperProxyV2SwapEnabledSet)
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
		it.Event = new(CopperProxyV2SwapEnabledSet)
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
func (it *CopperProxyV2SwapEnabledSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CopperProxyV2SwapEnabledSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CopperProxyV2SwapEnabledSet represents a SwapEnabledSet event raised by the CopperProxyV2 contract.
type CopperProxyV2SwapEnabledSet struct {
	Pool        common.Address
	SwapEnabled bool
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSwapEnabledSet is a free log retrieval operation binding the contract event 0xdc5bc5b27f91cbe9bad8b85e20c9519fb6d126629108f16d474af76579696ea9.
//
// Solidity: event SwapEnabledSet(address indexed pool, bool swapEnabled)
func (_CopperProxyV2 *CopperProxyV2Filterer) FilterSwapEnabledSet(opts *bind.FilterOpts, pool []common.Address) (*CopperProxyV2SwapEnabledSetIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.FilterLogs(opts, "SwapEnabledSet", poolRule)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2SwapEnabledSetIterator{contract: _CopperProxyV2.contract, event: "SwapEnabledSet", logs: logs, sub: sub}, nil
}

// WatchSwapEnabledSet is a free log subscription operation binding the contract event 0xdc5bc5b27f91cbe9bad8b85e20c9519fb6d126629108f16d474af76579696ea9.
//
// Solidity: event SwapEnabledSet(address indexed pool, bool swapEnabled)
func (_CopperProxyV2 *CopperProxyV2Filterer) WatchSwapEnabledSet(opts *bind.WatchOpts, sink chan<- *CopperProxyV2SwapEnabledSet, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.WatchLogs(opts, "SwapEnabledSet", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CopperProxyV2SwapEnabledSet)
				if err := _CopperProxyV2.contract.UnpackLog(event, "SwapEnabledSet", log); err != nil {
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

// ParseSwapEnabledSet is a log parse operation binding the contract event 0xdc5bc5b27f91cbe9bad8b85e20c9519fb6d126629108f16d474af76579696ea9.
//
// Solidity: event SwapEnabledSet(address indexed pool, bool swapEnabled)
func (_CopperProxyV2 *CopperProxyV2Filterer) ParseSwapEnabledSet(log types.Log) (*CopperProxyV2SwapEnabledSet, error) {
	event := new(CopperProxyV2SwapEnabledSet)
	if err := _CopperProxyV2.contract.UnpackLog(event, "SwapEnabledSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CopperProxyV2TransferredFeeIterator is returned from FilterTransferredFee and is used to iterate over the raw logs and unpacked data for TransferredFee events raised by the CopperProxyV2 contract.
type CopperProxyV2TransferredFeeIterator struct {
	Event *CopperProxyV2TransferredFee // Event containing the contract specifics and raw log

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
func (it *CopperProxyV2TransferredFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CopperProxyV2TransferredFee)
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
		it.Event = new(CopperProxyV2TransferredFee)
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
func (it *CopperProxyV2TransferredFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CopperProxyV2TransferredFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CopperProxyV2TransferredFee represents a TransferredFee event raised by the CopperProxyV2 contract.
type CopperProxyV2TransferredFee struct {
	Pool         common.Address
	Token        common.Address
	FeeRecipient common.Address
	FeeAmount    *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterTransferredFee is a free log retrieval operation binding the contract event 0x204ae686c4033ffe86d8c43a868b07572798d37b4f75a781bd55980b187a96ad.
//
// Solidity: event TransferredFee(address indexed pool, address token, address feeRecipient, uint256 feeAmount)
func (_CopperProxyV2 *CopperProxyV2Filterer) FilterTransferredFee(opts *bind.FilterOpts, pool []common.Address) (*CopperProxyV2TransferredFeeIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.FilterLogs(opts, "TransferredFee", poolRule)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2TransferredFeeIterator{contract: _CopperProxyV2.contract, event: "TransferredFee", logs: logs, sub: sub}, nil
}

// WatchTransferredFee is a free log subscription operation binding the contract event 0x204ae686c4033ffe86d8c43a868b07572798d37b4f75a781bd55980b187a96ad.
//
// Solidity: event TransferredFee(address indexed pool, address token, address feeRecipient, uint256 feeAmount)
func (_CopperProxyV2 *CopperProxyV2Filterer) WatchTransferredFee(opts *bind.WatchOpts, sink chan<- *CopperProxyV2TransferredFee, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.WatchLogs(opts, "TransferredFee", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CopperProxyV2TransferredFee)
				if err := _CopperProxyV2.contract.UnpackLog(event, "TransferredFee", log); err != nil {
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

// ParseTransferredFee is a log parse operation binding the contract event 0x204ae686c4033ffe86d8c43a868b07572798d37b4f75a781bd55980b187a96ad.
//
// Solidity: event TransferredFee(address indexed pool, address token, address feeRecipient, uint256 feeAmount)
func (_CopperProxyV2 *CopperProxyV2Filterer) ParseTransferredFee(log types.Log) (*CopperProxyV2TransferredFee, error) {
	event := new(CopperProxyV2TransferredFee)
	if err := _CopperProxyV2.contract.UnpackLog(event, "TransferredFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CopperProxyV2TransferredPoolOwnershipIterator is returned from FilterTransferredPoolOwnership and is used to iterate over the raw logs and unpacked data for TransferredPoolOwnership events raised by the CopperProxyV2 contract.
type CopperProxyV2TransferredPoolOwnershipIterator struct {
	Event *CopperProxyV2TransferredPoolOwnership // Event containing the contract specifics and raw log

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
func (it *CopperProxyV2TransferredPoolOwnershipIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CopperProxyV2TransferredPoolOwnership)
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
		it.Event = new(CopperProxyV2TransferredPoolOwnership)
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
func (it *CopperProxyV2TransferredPoolOwnershipIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CopperProxyV2TransferredPoolOwnershipIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CopperProxyV2TransferredPoolOwnership represents a TransferredPoolOwnership event raised by the CopperProxyV2 contract.
type CopperProxyV2TransferredPoolOwnership struct {
	Pool          common.Address
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterTransferredPoolOwnership is a free log retrieval operation binding the contract event 0x384b4ebfb7a1daf517a31e956ff005ea9f315e5a5f92ebee1e4a498e56a5c00e.
//
// Solidity: event TransferredPoolOwnership(address indexed pool, address previousOwner, address newOwner)
func (_CopperProxyV2 *CopperProxyV2Filterer) FilterTransferredPoolOwnership(opts *bind.FilterOpts, pool []common.Address) (*CopperProxyV2TransferredPoolOwnershipIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.FilterLogs(opts, "TransferredPoolOwnership", poolRule)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2TransferredPoolOwnershipIterator{contract: _CopperProxyV2.contract, event: "TransferredPoolOwnership", logs: logs, sub: sub}, nil
}

// WatchTransferredPoolOwnership is a free log subscription operation binding the contract event 0x384b4ebfb7a1daf517a31e956ff005ea9f315e5a5f92ebee1e4a498e56a5c00e.
//
// Solidity: event TransferredPoolOwnership(address indexed pool, address previousOwner, address newOwner)
func (_CopperProxyV2 *CopperProxyV2Filterer) WatchTransferredPoolOwnership(opts *bind.WatchOpts, sink chan<- *CopperProxyV2TransferredPoolOwnership, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.WatchLogs(opts, "TransferredPoolOwnership", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CopperProxyV2TransferredPoolOwnership)
				if err := _CopperProxyV2.contract.UnpackLog(event, "TransferredPoolOwnership", log); err != nil {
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

// ParseTransferredPoolOwnership is a log parse operation binding the contract event 0x384b4ebfb7a1daf517a31e956ff005ea9f315e5a5f92ebee1e4a498e56a5c00e.
//
// Solidity: event TransferredPoolOwnership(address indexed pool, address previousOwner, address newOwner)
func (_CopperProxyV2 *CopperProxyV2Filterer) ParseTransferredPoolOwnership(log types.Log) (*CopperProxyV2TransferredPoolOwnership, error) {
	event := new(CopperProxyV2TransferredPoolOwnership)
	if err := _CopperProxyV2.contract.UnpackLog(event, "TransferredPoolOwnership", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CopperProxyV2TransferredTokenIterator is returned from FilterTransferredToken and is used to iterate over the raw logs and unpacked data for TransferredToken events raised by the CopperProxyV2 contract.
type CopperProxyV2TransferredTokenIterator struct {
	Event *CopperProxyV2TransferredToken // Event containing the contract specifics and raw log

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
func (it *CopperProxyV2TransferredTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CopperProxyV2TransferredToken)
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
		it.Event = new(CopperProxyV2TransferredToken)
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
func (it *CopperProxyV2TransferredTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CopperProxyV2TransferredTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CopperProxyV2TransferredToken represents a TransferredToken event raised by the CopperProxyV2 contract.
type CopperProxyV2TransferredToken struct {
	Pool   common.Address
	Token  common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransferredToken is a free log retrieval operation binding the contract event 0x18197d7ddedf9f741835c97e5b80d0e808803c23812ccaeb0ab9bc9c08ee3645.
//
// Solidity: event TransferredToken(address indexed pool, address token, address to, uint256 amount)
func (_CopperProxyV2 *CopperProxyV2Filterer) FilterTransferredToken(opts *bind.FilterOpts, pool []common.Address) (*CopperProxyV2TransferredTokenIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.FilterLogs(opts, "TransferredToken", poolRule)
	if err != nil {
		return nil, err
	}
	return &CopperProxyV2TransferredTokenIterator{contract: _CopperProxyV2.contract, event: "TransferredToken", logs: logs, sub: sub}, nil
}

// WatchTransferredToken is a free log subscription operation binding the contract event 0x18197d7ddedf9f741835c97e5b80d0e808803c23812ccaeb0ab9bc9c08ee3645.
//
// Solidity: event TransferredToken(address indexed pool, address token, address to, uint256 amount)
func (_CopperProxyV2 *CopperProxyV2Filterer) WatchTransferredToken(opts *bind.WatchOpts, sink chan<- *CopperProxyV2TransferredToken, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _CopperProxyV2.contract.WatchLogs(opts, "TransferredToken", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CopperProxyV2TransferredToken)
				if err := _CopperProxyV2.contract.UnpackLog(event, "TransferredToken", log); err != nil {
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

// ParseTransferredToken is a log parse operation binding the contract event 0x18197d7ddedf9f741835c97e5b80d0e808803c23812ccaeb0ab9bc9c08ee3645.
//
// Solidity: event TransferredToken(address indexed pool, address token, address to, uint256 amount)
func (_CopperProxyV2 *CopperProxyV2Filterer) ParseTransferredToken(log types.Log) (*CopperProxyV2TransferredToken, error) {
	event := new(CopperProxyV2TransferredToken)
	if err := _CopperProxyV2.contract.UnpackLog(event, "TransferredToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
