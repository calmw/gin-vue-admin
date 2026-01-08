// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package binding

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

// AmmMetaData contains all meta data concerning the Amm contract.
var AmmMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"DeadlineUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"SellPercentageUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldValue\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newValue\",\"type\":\"address\"}],\"name\":\"receiverUpdate\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"SELLER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deadlineMinutes\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"depositMiniBtc\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isSellEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"miniBtcToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pancakeRouter\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"receiver\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"callerConfirmation\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"sellMiniBtc\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sellPercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_receive\",\"type\":\"address\"}],\"name\":\"setReceiver\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"toggleSell\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newDeadline\",\"type\":\"uint256\"}],\"name\":\"updateDeadline\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newToken\",\"type\":\"address\"}],\"name\":\"updateMiniBtcToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newRouter\",\"type\":\"address\"}],\"name\":\"updateRouter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newPercentage\",\"type\":\"uint256\"}],\"name\":\"updateSellPercentage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newToken\",\"type\":\"address\"}],\"name\":\"updateUsdtToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"usdtToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"withdrawAnyToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// AmmABI is the input ABI used to generate the binding from.
// Deprecated: Use AmmMetaData.ABI instead.
var AmmABI = AmmMetaData.ABI

// Amm is an auto generated Go binding around an Ethereum contract.
type Amm struct {
	AmmCaller     // Read-only binding to the contract
	AmmTransactor // Write-only binding to the contract
	AmmFilterer   // Log filterer for contract events
}

// AmmCaller is an auto generated read-only Go binding around an Ethereum contract.
type AmmCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AmmTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AmmTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AmmFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AmmFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AmmSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AmmSession struct {
	Contract     *Amm              // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AmmCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AmmCallerSession struct {
	Contract *AmmCaller    // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// AmmTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AmmTransactorSession struct {
	Contract     *AmmTransactor    // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AmmRaw is an auto generated low-level Go binding around an Ethereum contract.
type AmmRaw struct {
	Contract *Amm // Generic contract binding to access the raw methods on
}

// AmmCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AmmCallerRaw struct {
	Contract *AmmCaller // Generic read-only contract binding to access the raw methods on
}

// AmmTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AmmTransactorRaw struct {
	Contract *AmmTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAmm creates a new instance of Amm, bound to a specific deployed contract.
func NewAmm(address common.Address, backend bind.ContractBackend) (*Amm, error) {
	contract, err := bindAmm(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Amm{AmmCaller: AmmCaller{contract: contract}, AmmTransactor: AmmTransactor{contract: contract}, AmmFilterer: AmmFilterer{contract: contract}}, nil
}

// NewAmmCaller creates a new read-only instance of Amm, bound to a specific deployed contract.
func NewAmmCaller(address common.Address, caller bind.ContractCaller) (*AmmCaller, error) {
	contract, err := bindAmm(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AmmCaller{contract: contract}, nil
}

// NewAmmTransactor creates a new write-only instance of Amm, bound to a specific deployed contract.
func NewAmmTransactor(address common.Address, transactor bind.ContractTransactor) (*AmmTransactor, error) {
	contract, err := bindAmm(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AmmTransactor{contract: contract}, nil
}

// NewAmmFilterer creates a new log filterer instance of Amm, bound to a specific deployed contract.
func NewAmmFilterer(address common.Address, filterer bind.ContractFilterer) (*AmmFilterer, error) {
	contract, err := bindAmm(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AmmFilterer{contract: contract}, nil
}

// bindAmm binds a generic wrapper to an already deployed contract.
func bindAmm(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AmmMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Amm *AmmRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Amm.Contract.AmmCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Amm *AmmRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Amm.Contract.AmmTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Amm *AmmRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Amm.Contract.AmmTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Amm *AmmCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Amm.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Amm *AmmTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Amm.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Amm *AmmTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Amm.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Amm *AmmCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Amm *AmmSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Amm.Contract.DEFAULTADMINROLE(&_Amm.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Amm *AmmCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Amm.Contract.DEFAULTADMINROLE(&_Amm.CallOpts)
}

// SELLERROLE is a free data retrieval call binding the contract method 0xdbe4613d.
//
// Solidity: function SELLER_ROLE() view returns(bytes32)
func (_Amm *AmmCaller) SELLERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "SELLER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// SELLERROLE is a free data retrieval call binding the contract method 0xdbe4613d.
//
// Solidity: function SELLER_ROLE() view returns(bytes32)
func (_Amm *AmmSession) SELLERROLE() ([32]byte, error) {
	return _Amm.Contract.SELLERROLE(&_Amm.CallOpts)
}

// SELLERROLE is a free data retrieval call binding the contract method 0xdbe4613d.
//
// Solidity: function SELLER_ROLE() view returns(bytes32)
func (_Amm *AmmCallerSession) SELLERROLE() ([32]byte, error) {
	return _Amm.Contract.SELLERROLE(&_Amm.CallOpts)
}

// DeadlineMinutes is a free data retrieval call binding the contract method 0xc0cfc800.
//
// Solidity: function deadlineMinutes() view returns(uint256)
func (_Amm *AmmCaller) DeadlineMinutes(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "deadlineMinutes")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DeadlineMinutes is a free data retrieval call binding the contract method 0xc0cfc800.
//
// Solidity: function deadlineMinutes() view returns(uint256)
func (_Amm *AmmSession) DeadlineMinutes() (*big.Int, error) {
	return _Amm.Contract.DeadlineMinutes(&_Amm.CallOpts)
}

// DeadlineMinutes is a free data retrieval call binding the contract method 0xc0cfc800.
//
// Solidity: function deadlineMinutes() view returns(uint256)
func (_Amm *AmmCallerSession) DeadlineMinutes() (*big.Int, error) {
	return _Amm.Contract.DeadlineMinutes(&_Amm.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Amm *AmmCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Amm *AmmSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Amm.Contract.GetRoleAdmin(&_Amm.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Amm *AmmCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Amm.Contract.GetRoleAdmin(&_Amm.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Amm *AmmCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Amm *AmmSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Amm.Contract.HasRole(&_Amm.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Amm *AmmCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Amm.Contract.HasRole(&_Amm.CallOpts, role, account)
}

// IsSellEnabled is a free data retrieval call binding the contract method 0x9e17049d.
//
// Solidity: function isSellEnabled() view returns(bool)
func (_Amm *AmmCaller) IsSellEnabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "isSellEnabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsSellEnabled is a free data retrieval call binding the contract method 0x9e17049d.
//
// Solidity: function isSellEnabled() view returns(bool)
func (_Amm *AmmSession) IsSellEnabled() (bool, error) {
	return _Amm.Contract.IsSellEnabled(&_Amm.CallOpts)
}

// IsSellEnabled is a free data retrieval call binding the contract method 0x9e17049d.
//
// Solidity: function isSellEnabled() view returns(bool)
func (_Amm *AmmCallerSession) IsSellEnabled() (bool, error) {
	return _Amm.Contract.IsSellEnabled(&_Amm.CallOpts)
}

// MiniBtcToken is a free data retrieval call binding the contract method 0xe98bf539.
//
// Solidity: function miniBtcToken() view returns(address)
func (_Amm *AmmCaller) MiniBtcToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "miniBtcToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MiniBtcToken is a free data retrieval call binding the contract method 0xe98bf539.
//
// Solidity: function miniBtcToken() view returns(address)
func (_Amm *AmmSession) MiniBtcToken() (common.Address, error) {
	return _Amm.Contract.MiniBtcToken(&_Amm.CallOpts)
}

// MiniBtcToken is a free data retrieval call binding the contract method 0xe98bf539.
//
// Solidity: function miniBtcToken() view returns(address)
func (_Amm *AmmCallerSession) MiniBtcToken() (common.Address, error) {
	return _Amm.Contract.MiniBtcToken(&_Amm.CallOpts)
}

// PancakeRouter is a free data retrieval call binding the contract method 0xc21ebd07.
//
// Solidity: function pancakeRouter() view returns(address)
func (_Amm *AmmCaller) PancakeRouter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "pancakeRouter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PancakeRouter is a free data retrieval call binding the contract method 0xc21ebd07.
//
// Solidity: function pancakeRouter() view returns(address)
func (_Amm *AmmSession) PancakeRouter() (common.Address, error) {
	return _Amm.Contract.PancakeRouter(&_Amm.CallOpts)
}

// PancakeRouter is a free data retrieval call binding the contract method 0xc21ebd07.
//
// Solidity: function pancakeRouter() view returns(address)
func (_Amm *AmmCallerSession) PancakeRouter() (common.Address, error) {
	return _Amm.Contract.PancakeRouter(&_Amm.CallOpts)
}

// Receiver is a free data retrieval call binding the contract method 0xf7260d3e.
//
// Solidity: function receiver() view returns(address)
func (_Amm *AmmCaller) Receiver(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "receiver")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Receiver is a free data retrieval call binding the contract method 0xf7260d3e.
//
// Solidity: function receiver() view returns(address)
func (_Amm *AmmSession) Receiver() (common.Address, error) {
	return _Amm.Contract.Receiver(&_Amm.CallOpts)
}

// Receiver is a free data retrieval call binding the contract method 0xf7260d3e.
//
// Solidity: function receiver() view returns(address)
func (_Amm *AmmCallerSession) Receiver() (common.Address, error) {
	return _Amm.Contract.Receiver(&_Amm.CallOpts)
}

// SellPercentage is a free data retrieval call binding the contract method 0x135ec417.
//
// Solidity: function sellPercentage() view returns(uint256)
func (_Amm *AmmCaller) SellPercentage(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "sellPercentage")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SellPercentage is a free data retrieval call binding the contract method 0x135ec417.
//
// Solidity: function sellPercentage() view returns(uint256)
func (_Amm *AmmSession) SellPercentage() (*big.Int, error) {
	return _Amm.Contract.SellPercentage(&_Amm.CallOpts)
}

// SellPercentage is a free data retrieval call binding the contract method 0x135ec417.
//
// Solidity: function sellPercentage() view returns(uint256)
func (_Amm *AmmCallerSession) SellPercentage() (*big.Int, error) {
	return _Amm.Contract.SellPercentage(&_Amm.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Amm *AmmCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Amm *AmmSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Amm.Contract.SupportsInterface(&_Amm.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Amm *AmmCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Amm.Contract.SupportsInterface(&_Amm.CallOpts, interfaceId)
}

// UsdtToken is a free data retrieval call binding the contract method 0xa98ad46c.
//
// Solidity: function usdtToken() view returns(address)
func (_Amm *AmmCaller) UsdtToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Amm.contract.Call(opts, &out, "usdtToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UsdtToken is a free data retrieval call binding the contract method 0xa98ad46c.
//
// Solidity: function usdtToken() view returns(address)
func (_Amm *AmmSession) UsdtToken() (common.Address, error) {
	return _Amm.Contract.UsdtToken(&_Amm.CallOpts)
}

// UsdtToken is a free data retrieval call binding the contract method 0xa98ad46c.
//
// Solidity: function usdtToken() view returns(address)
func (_Amm *AmmCallerSession) UsdtToken() (common.Address, error) {
	return _Amm.Contract.UsdtToken(&_Amm.CallOpts)
}

// DepositMiniBtc is a paid mutator transaction binding the contract method 0x1adcf8df.
//
// Solidity: function depositMiniBtc(uint256 amount) returns()
func (_Amm *AmmTransactor) DepositMiniBtc(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "depositMiniBtc", amount)
}

// DepositMiniBtc is a paid mutator transaction binding the contract method 0x1adcf8df.
//
// Solidity: function depositMiniBtc(uint256 amount) returns()
func (_Amm *AmmSession) DepositMiniBtc(amount *big.Int) (*types.Transaction, error) {
	return _Amm.Contract.DepositMiniBtc(&_Amm.TransactOpts, amount)
}

// DepositMiniBtc is a paid mutator transaction binding the contract method 0x1adcf8df.
//
// Solidity: function depositMiniBtc(uint256 amount) returns()
func (_Amm *AmmTransactorSession) DepositMiniBtc(amount *big.Int) (*types.Transaction, error) {
	return _Amm.Contract.DepositMiniBtc(&_Amm.TransactOpts, amount)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Amm *AmmTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Amm *AmmSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Amm.Contract.GrantRole(&_Amm.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Amm *AmmTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Amm.Contract.GrantRole(&_Amm.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Amm *AmmTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Amm *AmmSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Amm.Contract.RenounceRole(&_Amm.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Amm *AmmTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Amm.Contract.RenounceRole(&_Amm.TransactOpts, role, callerConfirmation)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Amm *AmmTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Amm *AmmSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Amm.Contract.RevokeRole(&_Amm.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Amm *AmmTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Amm.Contract.RevokeRole(&_Amm.TransactOpts, role, account)
}

// SellMiniBtc is a paid mutator transaction binding the contract method 0xab21d9b5.
//
// Solidity: function sellMiniBtc(uint256 amount) returns()
func (_Amm *AmmTransactor) SellMiniBtc(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "sellMiniBtc", amount)
}

// SellMiniBtc is a paid mutator transaction binding the contract method 0xab21d9b5.
//
// Solidity: function sellMiniBtc(uint256 amount) returns()
func (_Amm *AmmSession) SellMiniBtc(amount *big.Int) (*types.Transaction, error) {
	return _Amm.Contract.SellMiniBtc(&_Amm.TransactOpts, amount)
}

// SellMiniBtc is a paid mutator transaction binding the contract method 0xab21d9b5.
//
// Solidity: function sellMiniBtc(uint256 amount) returns()
func (_Amm *AmmTransactorSession) SellMiniBtc(amount *big.Int) (*types.Transaction, error) {
	return _Amm.Contract.SellMiniBtc(&_Amm.TransactOpts, amount)
}

// SetReceiver is a paid mutator transaction binding the contract method 0x718da7ee.
//
// Solidity: function setReceiver(address _receive) returns()
func (_Amm *AmmTransactor) SetReceiver(opts *bind.TransactOpts, _receive common.Address) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "setReceiver", _receive)
}

// SetReceiver is a paid mutator transaction binding the contract method 0x718da7ee.
//
// Solidity: function setReceiver(address _receive) returns()
func (_Amm *AmmSession) SetReceiver(_receive common.Address) (*types.Transaction, error) {
	return _Amm.Contract.SetReceiver(&_Amm.TransactOpts, _receive)
}

// SetReceiver is a paid mutator transaction binding the contract method 0x718da7ee.
//
// Solidity: function setReceiver(address _receive) returns()
func (_Amm *AmmTransactorSession) SetReceiver(_receive common.Address) (*types.Transaction, error) {
	return _Amm.Contract.SetReceiver(&_Amm.TransactOpts, _receive)
}

// ToggleSell is a paid mutator transaction binding the contract method 0x81a81896.
//
// Solidity: function toggleSell() returns()
func (_Amm *AmmTransactor) ToggleSell(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "toggleSell")
}

// ToggleSell is a paid mutator transaction binding the contract method 0x81a81896.
//
// Solidity: function toggleSell() returns()
func (_Amm *AmmSession) ToggleSell() (*types.Transaction, error) {
	return _Amm.Contract.ToggleSell(&_Amm.TransactOpts)
}

// ToggleSell is a paid mutator transaction binding the contract method 0x81a81896.
//
// Solidity: function toggleSell() returns()
func (_Amm *AmmTransactorSession) ToggleSell() (*types.Transaction, error) {
	return _Amm.Contract.ToggleSell(&_Amm.TransactOpts)
}

// UpdateDeadline is a paid mutator transaction binding the contract method 0x42af1884.
//
// Solidity: function updateDeadline(uint256 newDeadline) returns()
func (_Amm *AmmTransactor) UpdateDeadline(opts *bind.TransactOpts, newDeadline *big.Int) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "updateDeadline", newDeadline)
}

// UpdateDeadline is a paid mutator transaction binding the contract method 0x42af1884.
//
// Solidity: function updateDeadline(uint256 newDeadline) returns()
func (_Amm *AmmSession) UpdateDeadline(newDeadline *big.Int) (*types.Transaction, error) {
	return _Amm.Contract.UpdateDeadline(&_Amm.TransactOpts, newDeadline)
}

// UpdateDeadline is a paid mutator transaction binding the contract method 0x42af1884.
//
// Solidity: function updateDeadline(uint256 newDeadline) returns()
func (_Amm *AmmTransactorSession) UpdateDeadline(newDeadline *big.Int) (*types.Transaction, error) {
	return _Amm.Contract.UpdateDeadline(&_Amm.TransactOpts, newDeadline)
}

// UpdateMiniBtcToken is a paid mutator transaction binding the contract method 0x6d037f89.
//
// Solidity: function updateMiniBtcToken(address newToken) returns()
func (_Amm *AmmTransactor) UpdateMiniBtcToken(opts *bind.TransactOpts, newToken common.Address) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "updateMiniBtcToken", newToken)
}

// UpdateMiniBtcToken is a paid mutator transaction binding the contract method 0x6d037f89.
//
// Solidity: function updateMiniBtcToken(address newToken) returns()
func (_Amm *AmmSession) UpdateMiniBtcToken(newToken common.Address) (*types.Transaction, error) {
	return _Amm.Contract.UpdateMiniBtcToken(&_Amm.TransactOpts, newToken)
}

// UpdateMiniBtcToken is a paid mutator transaction binding the contract method 0x6d037f89.
//
// Solidity: function updateMiniBtcToken(address newToken) returns()
func (_Amm *AmmTransactorSession) UpdateMiniBtcToken(newToken common.Address) (*types.Transaction, error) {
	return _Amm.Contract.UpdateMiniBtcToken(&_Amm.TransactOpts, newToken)
}

// UpdateRouter is a paid mutator transaction binding the contract method 0xc851cc32.
//
// Solidity: function updateRouter(address newRouter) returns()
func (_Amm *AmmTransactor) UpdateRouter(opts *bind.TransactOpts, newRouter common.Address) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "updateRouter", newRouter)
}

// UpdateRouter is a paid mutator transaction binding the contract method 0xc851cc32.
//
// Solidity: function updateRouter(address newRouter) returns()
func (_Amm *AmmSession) UpdateRouter(newRouter common.Address) (*types.Transaction, error) {
	return _Amm.Contract.UpdateRouter(&_Amm.TransactOpts, newRouter)
}

// UpdateRouter is a paid mutator transaction binding the contract method 0xc851cc32.
//
// Solidity: function updateRouter(address newRouter) returns()
func (_Amm *AmmTransactorSession) UpdateRouter(newRouter common.Address) (*types.Transaction, error) {
	return _Amm.Contract.UpdateRouter(&_Amm.TransactOpts, newRouter)
}

// UpdateSellPercentage is a paid mutator transaction binding the contract method 0x58e83d60.
//
// Solidity: function updateSellPercentage(uint256 newPercentage) returns()
func (_Amm *AmmTransactor) UpdateSellPercentage(opts *bind.TransactOpts, newPercentage *big.Int) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "updateSellPercentage", newPercentage)
}

// UpdateSellPercentage is a paid mutator transaction binding the contract method 0x58e83d60.
//
// Solidity: function updateSellPercentage(uint256 newPercentage) returns()
func (_Amm *AmmSession) UpdateSellPercentage(newPercentage *big.Int) (*types.Transaction, error) {
	return _Amm.Contract.UpdateSellPercentage(&_Amm.TransactOpts, newPercentage)
}

// UpdateSellPercentage is a paid mutator transaction binding the contract method 0x58e83d60.
//
// Solidity: function updateSellPercentage(uint256 newPercentage) returns()
func (_Amm *AmmTransactorSession) UpdateSellPercentage(newPercentage *big.Int) (*types.Transaction, error) {
	return _Amm.Contract.UpdateSellPercentage(&_Amm.TransactOpts, newPercentage)
}

// UpdateUsdtToken is a paid mutator transaction binding the contract method 0x23f6284e.
//
// Solidity: function updateUsdtToken(address newToken) returns()
func (_Amm *AmmTransactor) UpdateUsdtToken(opts *bind.TransactOpts, newToken common.Address) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "updateUsdtToken", newToken)
}

// UpdateUsdtToken is a paid mutator transaction binding the contract method 0x23f6284e.
//
// Solidity: function updateUsdtToken(address newToken) returns()
func (_Amm *AmmSession) UpdateUsdtToken(newToken common.Address) (*types.Transaction, error) {
	return _Amm.Contract.UpdateUsdtToken(&_Amm.TransactOpts, newToken)
}

// UpdateUsdtToken is a paid mutator transaction binding the contract method 0x23f6284e.
//
// Solidity: function updateUsdtToken(address newToken) returns()
func (_Amm *AmmTransactorSession) UpdateUsdtToken(newToken common.Address) (*types.Transaction, error) {
	return _Amm.Contract.UpdateUsdtToken(&_Amm.TransactOpts, newToken)
}

// WithdrawAnyToken is a paid mutator transaction binding the contract method 0x7892766c.
//
// Solidity: function withdrawAnyToken(address token) returns()
func (_Amm *AmmTransactor) WithdrawAnyToken(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _Amm.contract.Transact(opts, "withdrawAnyToken", token)
}

// WithdrawAnyToken is a paid mutator transaction binding the contract method 0x7892766c.
//
// Solidity: function withdrawAnyToken(address token) returns()
func (_Amm *AmmSession) WithdrawAnyToken(token common.Address) (*types.Transaction, error) {
	return _Amm.Contract.WithdrawAnyToken(&_Amm.TransactOpts, token)
}

// WithdrawAnyToken is a paid mutator transaction binding the contract method 0x7892766c.
//
// Solidity: function withdrawAnyToken(address token) returns()
func (_Amm *AmmTransactorSession) WithdrawAnyToken(token common.Address) (*types.Transaction, error) {
	return _Amm.Contract.WithdrawAnyToken(&_Amm.TransactOpts, token)
}

// AmmDeadlineUpdatedIterator is returned from FilterDeadlineUpdated and is used to iterate over the raw logs and unpacked data for DeadlineUpdated events raised by the Amm contract.
type AmmDeadlineUpdatedIterator struct {
	Event *AmmDeadlineUpdated // Event containing the contract specifics and raw log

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
func (it *AmmDeadlineUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AmmDeadlineUpdated)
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
		it.Event = new(AmmDeadlineUpdated)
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
func (it *AmmDeadlineUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AmmDeadlineUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AmmDeadlineUpdated represents a DeadlineUpdated event raised by the Amm contract.
type AmmDeadlineUpdated struct {
	OldValue *big.Int
	NewValue *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterDeadlineUpdated is a free log retrieval operation binding the contract event 0xbfb1e20570acd6db936dc28292a9db9de145f981e96fcc1d2687595396f30f3d.
//
// Solidity: event DeadlineUpdated(uint256 oldValue, uint256 newValue)
func (_Amm *AmmFilterer) FilterDeadlineUpdated(opts *bind.FilterOpts) (*AmmDeadlineUpdatedIterator, error) {

	logs, sub, err := _Amm.contract.FilterLogs(opts, "DeadlineUpdated")
	if err != nil {
		return nil, err
	}
	return &AmmDeadlineUpdatedIterator{contract: _Amm.contract, event: "DeadlineUpdated", logs: logs, sub: sub}, nil
}

// WatchDeadlineUpdated is a free log subscription operation binding the contract event 0xbfb1e20570acd6db936dc28292a9db9de145f981e96fcc1d2687595396f30f3d.
//
// Solidity: event DeadlineUpdated(uint256 oldValue, uint256 newValue)
func (_Amm *AmmFilterer) WatchDeadlineUpdated(opts *bind.WatchOpts, sink chan<- *AmmDeadlineUpdated) (event.Subscription, error) {

	logs, sub, err := _Amm.contract.WatchLogs(opts, "DeadlineUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AmmDeadlineUpdated)
				if err := _Amm.contract.UnpackLog(event, "DeadlineUpdated", log); err != nil {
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

// ParseDeadlineUpdated is a log parse operation binding the contract event 0xbfb1e20570acd6db936dc28292a9db9de145f981e96fcc1d2687595396f30f3d.
//
// Solidity: event DeadlineUpdated(uint256 oldValue, uint256 newValue)
func (_Amm *AmmFilterer) ParseDeadlineUpdated(log types.Log) (*AmmDeadlineUpdated, error) {
	event := new(AmmDeadlineUpdated)
	if err := _Amm.contract.UnpackLog(event, "DeadlineUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AmmRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the Amm contract.
type AmmRoleAdminChangedIterator struct {
	Event *AmmRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *AmmRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AmmRoleAdminChanged)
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
		it.Event = new(AmmRoleAdminChanged)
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
func (it *AmmRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AmmRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AmmRoleAdminChanged represents a RoleAdminChanged event raised by the Amm contract.
type AmmRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Amm *AmmFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*AmmRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _Amm.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &AmmRoleAdminChangedIterator{contract: _Amm.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Amm *AmmFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *AmmRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _Amm.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AmmRoleAdminChanged)
				if err := _Amm.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Amm *AmmFilterer) ParseRoleAdminChanged(log types.Log) (*AmmRoleAdminChanged, error) {
	event := new(AmmRoleAdminChanged)
	if err := _Amm.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AmmRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the Amm contract.
type AmmRoleGrantedIterator struct {
	Event *AmmRoleGranted // Event containing the contract specifics and raw log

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
func (it *AmmRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AmmRoleGranted)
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
		it.Event = new(AmmRoleGranted)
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
func (it *AmmRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AmmRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AmmRoleGranted represents a RoleGranted event raised by the Amm contract.
type AmmRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Amm *AmmFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*AmmRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Amm.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &AmmRoleGrantedIterator{contract: _Amm.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Amm *AmmFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *AmmRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Amm.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AmmRoleGranted)
				if err := _Amm.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Amm *AmmFilterer) ParseRoleGranted(log types.Log) (*AmmRoleGranted, error) {
	event := new(AmmRoleGranted)
	if err := _Amm.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AmmRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the Amm contract.
type AmmRoleRevokedIterator struct {
	Event *AmmRoleRevoked // Event containing the contract specifics and raw log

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
func (it *AmmRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AmmRoleRevoked)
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
		it.Event = new(AmmRoleRevoked)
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
func (it *AmmRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AmmRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AmmRoleRevoked represents a RoleRevoked event raised by the Amm contract.
type AmmRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Amm *AmmFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*AmmRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Amm.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &AmmRoleRevokedIterator{contract: _Amm.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Amm *AmmFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *AmmRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Amm.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AmmRoleRevoked)
				if err := _Amm.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Amm *AmmFilterer) ParseRoleRevoked(log types.Log) (*AmmRoleRevoked, error) {
	event := new(AmmRoleRevoked)
	if err := _Amm.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AmmSellPercentageUpdatedIterator is returned from FilterSellPercentageUpdated and is used to iterate over the raw logs and unpacked data for SellPercentageUpdated events raised by the Amm contract.
type AmmSellPercentageUpdatedIterator struct {
	Event *AmmSellPercentageUpdated // Event containing the contract specifics and raw log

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
func (it *AmmSellPercentageUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AmmSellPercentageUpdated)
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
		it.Event = new(AmmSellPercentageUpdated)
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
func (it *AmmSellPercentageUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AmmSellPercentageUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AmmSellPercentageUpdated represents a SellPercentageUpdated event raised by the Amm contract.
type AmmSellPercentageUpdated struct {
	OldValue *big.Int
	NewValue *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSellPercentageUpdated is a free log retrieval operation binding the contract event 0x8386fd49d9578448acb24c19aad6f9fd1ca645d7f674307fd9f971d15c843475.
//
// Solidity: event SellPercentageUpdated(uint256 oldValue, uint256 newValue)
func (_Amm *AmmFilterer) FilterSellPercentageUpdated(opts *bind.FilterOpts) (*AmmSellPercentageUpdatedIterator, error) {

	logs, sub, err := _Amm.contract.FilterLogs(opts, "SellPercentageUpdated")
	if err != nil {
		return nil, err
	}
	return &AmmSellPercentageUpdatedIterator{contract: _Amm.contract, event: "SellPercentageUpdated", logs: logs, sub: sub}, nil
}

// WatchSellPercentageUpdated is a free log subscription operation binding the contract event 0x8386fd49d9578448acb24c19aad6f9fd1ca645d7f674307fd9f971d15c843475.
//
// Solidity: event SellPercentageUpdated(uint256 oldValue, uint256 newValue)
func (_Amm *AmmFilterer) WatchSellPercentageUpdated(opts *bind.WatchOpts, sink chan<- *AmmSellPercentageUpdated) (event.Subscription, error) {

	logs, sub, err := _Amm.contract.WatchLogs(opts, "SellPercentageUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AmmSellPercentageUpdated)
				if err := _Amm.contract.UnpackLog(event, "SellPercentageUpdated", log); err != nil {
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

// ParseSellPercentageUpdated is a log parse operation binding the contract event 0x8386fd49d9578448acb24c19aad6f9fd1ca645d7f674307fd9f971d15c843475.
//
// Solidity: event SellPercentageUpdated(uint256 oldValue, uint256 newValue)
func (_Amm *AmmFilterer) ParseSellPercentageUpdated(log types.Log) (*AmmSellPercentageUpdated, error) {
	event := new(AmmSellPercentageUpdated)
	if err := _Amm.contract.UnpackLog(event, "SellPercentageUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AmmReceiverUpdateIterator is returned from FilterReceiverUpdate and is used to iterate over the raw logs and unpacked data for ReceiverUpdate events raised by the Amm contract.
type AmmReceiverUpdateIterator struct {
	Event *AmmReceiverUpdate // Event containing the contract specifics and raw log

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
func (it *AmmReceiverUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AmmReceiverUpdate)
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
		it.Event = new(AmmReceiverUpdate)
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
func (it *AmmReceiverUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AmmReceiverUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AmmReceiverUpdate represents a ReceiverUpdate event raised by the Amm contract.
type AmmReceiverUpdate struct {
	OldValue common.Address
	NewValue common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterReceiverUpdate is a free log retrieval operation binding the contract event 0x1cc1ce20e148146833e96d8e46364f7eb4ab2f445a85b5c8cdbd171c4cffa620.
//
// Solidity: event receiverUpdate(address oldValue, address newValue)
func (_Amm *AmmFilterer) FilterReceiverUpdate(opts *bind.FilterOpts) (*AmmReceiverUpdateIterator, error) {

	logs, sub, err := _Amm.contract.FilterLogs(opts, "receiverUpdate")
	if err != nil {
		return nil, err
	}
	return &AmmReceiverUpdateIterator{contract: _Amm.contract, event: "receiverUpdate", logs: logs, sub: sub}, nil
}

// WatchReceiverUpdate is a free log subscription operation binding the contract event 0x1cc1ce20e148146833e96d8e46364f7eb4ab2f445a85b5c8cdbd171c4cffa620.
//
// Solidity: event receiverUpdate(address oldValue, address newValue)
func (_Amm *AmmFilterer) WatchReceiverUpdate(opts *bind.WatchOpts, sink chan<- *AmmReceiverUpdate) (event.Subscription, error) {

	logs, sub, err := _Amm.contract.WatchLogs(opts, "receiverUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AmmReceiverUpdate)
				if err := _Amm.contract.UnpackLog(event, "receiverUpdate", log); err != nil {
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

// ParseReceiverUpdate is a log parse operation binding the contract event 0x1cc1ce20e148146833e96d8e46364f7eb4ab2f445a85b5c8cdbd171c4cffa620.
//
// Solidity: event receiverUpdate(address oldValue, address newValue)
func (_Amm *AmmFilterer) ParseReceiverUpdate(log types.Log) (*AmmReceiverUpdate, error) {
	event := new(AmmReceiverUpdate)
	if err := _Amm.contract.UnpackLog(event, "receiverUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
