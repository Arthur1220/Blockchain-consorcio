// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contract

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

// ConsortiumRegistryTransferRecord is an auto generated low-level Go binding around an user-defined struct.
type ConsortiumRegistryTransferRecord struct {
	Timestamp           *big.Int
	PreviousOwnerHash   [32]byte
	TransactionMetaHash [32]byte
}

// ContractMetaData contains all meta data concerning the Contract contract.
var ContractMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes16\",\"name\":\"consortiumId\",\"type\":\"bytes16\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"ownerHash\",\"type\":\"bytes32\"}],\"name\":\"ConsortiumRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes16\",\"name\":\"consortiumId\",\"type\":\"bytes16\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newOwnerHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"metaHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ConsortiumTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes16\",\"name\":\"\",\"type\":\"bytes16\"}],\"name\":\"currentOwnerHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes16\",\"name\":\"_consortiumId\",\"type\":\"bytes16\"}],\"name\":\"getHistory\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"previousOwnerHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"transactionMetaHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConsortiumRegistry.TransferRecord[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes16\",\"name\":\"_consortiumId\",\"type\":\"bytes16\"}],\"name\":\"getHistoryCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes16\",\"name\":\"_consortiumId\",\"type\":\"bytes16\"},{\"internalType\":\"bytes32\",\"name\":\"_ownerHash\",\"type\":\"bytes32\"}],\"name\":\"registerConsortium\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes16\",\"name\":\"\",\"type\":\"bytes16\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"transferHistory\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"previousOwnerHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"transactionMetaHash\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes16\",\"name\":\"_consortiumId\",\"type\":\"bytes16\"},{\"internalType\":\"bytes32\",\"name\":\"_newOwnerHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"_metaHash\",\"type\":\"bytes32\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561001057600080fd5b5033600073ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16036100845760006040517f1e4fbdf700000000000000000000000000000000000000000000000000000000815260040161007b919061019e565b60405180910390fd5b6100938161009960201b60201c565b506101b9565b60008060009054906101000a900473ffffffffffffffffffffffffffffffffffffffff169050816000806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508173ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e060405160405180910390a35050565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b60006101888261015d565b9050919050565b6101988161017d565b82525050565b60006020820190506101b3600083018461018f565b92915050565b610fcc806101c86000396000f3fe608060405234801561001057600080fd5b50600436106100935760003560e01c80638da5cb5b116100665780638da5cb5b1461011e578063abcace221461013c578063bf12e82514610158578063cd6923cc1461018a578063f2fde38b146101ba57610093565b80633b38a2d8146100985780634836177e146100c85780636333f3cc146100e4578063715018a614610114575b600080fd5b6100b260048036038101906100ad919061093d565b6101d6565b6040516100bf9190610a8d565b60405180910390f35b6100e260048036038101906100dd9190610adb565b61028c565b005b6100fe60048036038101906100f9919061093d565b6104cd565b60405161010b9190610b3d565b60405180910390f35b61011c610513565b005b610126610527565b6040516101339190610b99565b60405180910390f35b61015660048036038101906101519190610bb4565b610550565b005b610172600480360381019061016d9190610c20565b6106a8565b60405161018193929190610c6f565b60405180910390f35b6101a4600480360381019061019f919061093d565b6106ef565b6040516101b19190610ca6565b60405180910390f35b6101d460048036038101906101cf9190610ced565b610707565b005b606060026000836fffffffffffffffffffffffffffffffff19166fffffffffffffffffffffffffffffffff19168152602001908152602001600020805480602002602001604051908101604052809291908181526020016000905b828210156102815783829060005260206000209060030201604051806060016040529081600082015481526020016001820154815260200160028201548152505081526020019060010190610231565b505050509050919050565b61029461078d565b600060016000856fffffffffffffffffffffffffffffffff19166fffffffffffffffffffffffffffffffff191681526020019081526020016000205490506000801b8103610317576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161030e90610d77565b60405180910390fd5b6000801b830361035c576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161035390610de3565b60405180910390fd5b82810361039e576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161039590610e75565b60405180910390fd5b60026000856fffffffffffffffffffffffffffffffff19166fffffffffffffffffffffffffffffffff19168152602001908152602001600020604051806060016040528042815260200183815260200184815250908060018154018082558091505060019003906000526020600020906003020160009091909190915060008201518160000155602082015181600101556040820151816002015550508260016000866fffffffffffffffffffffffffffffffff19166fffffffffffffffffffffffffffffffff191681526020019081526020016000208190555082846fffffffffffffffffffffffffffffffff19167fcd3effe7ba140ba46debc2a618afb6e85071cdd3e3d53d1c3cb18de70456436584426040516104bf929190610e95565b60405180910390a350505050565b600060026000836fffffffffffffffffffffffffffffffff19166fffffffffffffffffffffffffffffffff19168152602001908152602001600020805490509050919050565b61051b61078d565b6105256000610814565b565b60008060009054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905090565b61055861078d565b6000801b60016000846fffffffffffffffffffffffffffffffff19166fffffffffffffffffffffffffffffffff1916815260200190815260200160002054146105d6576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016105cd90610f0a565b60405180910390fd5b6000801b810361061b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161061290610f76565b60405180910390fd5b8060016000846fffffffffffffffffffffffffffffffff19166fffffffffffffffffffffffffffffffff1916815260200190815260200160002081905550816fffffffffffffffffffffffffffffffff19167f4b5f645f5809f446f6ced81a2eb7a9655944cabbdc3da8a7b40650b2e322f5df8260405161069c9190610ca6565b60405180910390a25050565b600260205281600052604060002081815481106106c457600080fd5b9060005260206000209060030201600091509150508060000154908060010154908060020154905083565b60016020528060005260406000206000915090505481565b61070f61078d565b600073ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16036107815760006040517f1e4fbdf70000000000000000000000000000000000000000000000000000000081526004016107789190610b99565b60405180910390fd5b61078a81610814565b50565b6107956108d8565b73ffffffffffffffffffffffffffffffffffffffff166107b3610527565b73ffffffffffffffffffffffffffffffffffffffff1614610812576107d66108d8565b6040517f118cdaa70000000000000000000000000000000000000000000000000000000081526004016108099190610b99565b60405180910390fd5b565b60008060009054906101000a900473ffffffffffffffffffffffffffffffffffffffff169050816000806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508173ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e060405160405180910390a35050565b600033905090565b600080fd5b60007fffffffffffffffffffffffffffffffff0000000000000000000000000000000082169050919050565b61091a816108e5565b811461092557600080fd5b50565b60008135905061093781610911565b92915050565b600060208284031215610953576109526108e0565b5b600061096184828501610928565b91505092915050565b600081519050919050565b600082825260208201905092915050565b6000819050602082019050919050565b6000819050919050565b6109a981610996565b82525050565b6000819050919050565b6109c2816109af565b82525050565b6060820160008201516109de60008501826109a0565b5060208201516109f160208501826109b9565b506040820151610a0460408501826109b9565b50505050565b6000610a1683836109c8565b60608301905092915050565b6000602082019050919050565b6000610a3a8261096a565b610a448185610975565b9350610a4f83610986565b8060005b83811015610a80578151610a678882610a0a565b9750610a7283610a22565b925050600181019050610a53565b5085935050505092915050565b60006020820190508181036000830152610aa78184610a2f565b905092915050565b610ab8816109af565b8114610ac357600080fd5b50565b600081359050610ad581610aaf565b92915050565b600080600060608486031215610af457610af36108e0565b5b6000610b0286828701610928565b9350506020610b1386828701610ac6565b9250506040610b2486828701610ac6565b9150509250925092565b610b3781610996565b82525050565b6000602082019050610b526000830184610b2e565b92915050565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b6000610b8382610b58565b9050919050565b610b9381610b78565b82525050565b6000602082019050610bae6000830184610b8a565b92915050565b60008060408385031215610bcb57610bca6108e0565b5b6000610bd985828601610928565b9250506020610bea85828601610ac6565b9150509250929050565b610bfd81610996565b8114610c0857600080fd5b50565b600081359050610c1a81610bf4565b92915050565b60008060408385031215610c3757610c366108e0565b5b6000610c4585828601610928565b9250506020610c5685828601610c0b565b9150509250929050565b610c69816109af565b82525050565b6000606082019050610c846000830186610b2e565b610c916020830185610c60565b610c9e6040830184610c60565b949350505050565b6000602082019050610cbb6000830184610c60565b92915050565b610cca81610b78565b8114610cd557600080fd5b50565b600081359050610ce781610cc1565b92915050565b600060208284031215610d0357610d026108e0565b5b6000610d1184828501610cd8565b91505092915050565b600082825260208201905092915050565b7f436f6e736f7263696f206e616f20657869737465000000000000000000000000600082015250565b6000610d61601483610d1a565b9150610d6c82610d2b565b602082019050919050565b60006020820190508181036000830152610d9081610d54565b9050919050565b7f4861736820646f206e6f766f20646f6e6f20696e76616c69646f000000000000600082015250565b6000610dcd601a83610d1a565b9150610dd882610d97565b602082019050919050565b60006020820190508181036000830152610dfc81610dc0565b9050919050565b7f4e6f766f20646f6e6f206465766520736572206469666572656e746520646f2060008201527f617475616c000000000000000000000000000000000000000000000000000000602082015250565b6000610e5f602583610d1a565b9150610e6a82610e03565b604082019050919050565b60006020820190508181036000830152610e8e81610e52565b9050919050565b6000604082019050610eaa6000830185610c60565b610eb76020830184610b2e565b9392505050565b7f436f6e736f7263696f206a61207265676973747261646f000000000000000000600082015250565b6000610ef4601783610d1a565b9150610eff82610ebe565b602082019050919050565b60006020820190508181036000830152610f2381610ee7565b9050919050565b7f4861736820646f20646f6e6f20696e76616c69646f0000000000000000000000600082015250565b6000610f60601583610d1a565b9150610f6b82610f2a565b602082019050919050565b60006020820190508181036000830152610f8f81610f53565b905091905056fea26469706673582212205dc2904a6ac7ec0d387d152dd56ab04a470b2f78efa16f938159df95f8c2646764736f6c634300081c0033",
}

// ContractABI is the input ABI used to generate the binding from.
// Deprecated: Use ContractMetaData.ABI instead.
var ContractABI = ContractMetaData.ABI

// ContractBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ContractMetaData.Bin instead.
var ContractBin = ContractMetaData.Bin

// DeployContract deploys a new Ethereum contract, binding an instance of Contract to it.
func DeployContract(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Contract, error) {
	parsed, err := ContractMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ContractBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Contract{ContractCaller: ContractCaller{contract: contract}, ContractTransactor: ContractTransactor{contract: contract}, ContractFilterer: ContractFilterer{contract: contract}}, nil
}

// Contract is an auto generated Go binding around an Ethereum contract.
type Contract struct {
	ContractCaller     // Read-only binding to the contract
	ContractTransactor // Write-only binding to the contract
	ContractFilterer   // Log filterer for contract events
}

// ContractCaller is an auto generated read-only Go binding around an Ethereum contract.
type ContractCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ContractTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ContractTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ContractFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ContractFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ContractSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ContractSession struct {
	Contract     *Contract         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ContractCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ContractCallerSession struct {
	Contract *ContractCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// ContractTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ContractTransactorSession struct {
	Contract     *ContractTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// ContractRaw is an auto generated low-level Go binding around an Ethereum contract.
type ContractRaw struct {
	Contract *Contract // Generic contract binding to access the raw methods on
}

// ContractCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ContractCallerRaw struct {
	Contract *ContractCaller // Generic read-only contract binding to access the raw methods on
}

// ContractTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ContractTransactorRaw struct {
	Contract *ContractTransactor // Generic write-only contract binding to access the raw methods on
}

// NewContract creates a new instance of Contract, bound to a specific deployed contract.
func NewContract(address common.Address, backend bind.ContractBackend) (*Contract, error) {
	contract, err := bindContract(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Contract{ContractCaller: ContractCaller{contract: contract}, ContractTransactor: ContractTransactor{contract: contract}, ContractFilterer: ContractFilterer{contract: contract}}, nil
}

// NewContractCaller creates a new read-only instance of Contract, bound to a specific deployed contract.
func NewContractCaller(address common.Address, caller bind.ContractCaller) (*ContractCaller, error) {
	contract, err := bindContract(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ContractCaller{contract: contract}, nil
}

// NewContractTransactor creates a new write-only instance of Contract, bound to a specific deployed contract.
func NewContractTransactor(address common.Address, transactor bind.ContractTransactor) (*ContractTransactor, error) {
	contract, err := bindContract(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ContractTransactor{contract: contract}, nil
}

// NewContractFilterer creates a new log filterer instance of Contract, bound to a specific deployed contract.
func NewContractFilterer(address common.Address, filterer bind.ContractFilterer) (*ContractFilterer, error) {
	contract, err := bindContract(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ContractFilterer{contract: contract}, nil
}

// bindContract binds a generic wrapper to an already deployed contract.
func bindContract(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ContractMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Contract *ContractRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Contract.Contract.ContractCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Contract *ContractRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Contract.Contract.ContractTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Contract *ContractRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Contract.Contract.ContractTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Contract *ContractCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Contract.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Contract *ContractTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Contract.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Contract *ContractTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Contract.Contract.contract.Transact(opts, method, params...)
}

// CurrentOwnerHash is a free data retrieval call binding the contract method 0xcd6923cc.
//
// Solidity: function currentOwnerHash(bytes16 ) view returns(bytes32)
func (_Contract *ContractCaller) CurrentOwnerHash(opts *bind.CallOpts, arg0 [16]byte) ([32]byte, error) {
	var out []interface{}
	err := _Contract.contract.Call(opts, &out, "currentOwnerHash", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// CurrentOwnerHash is a free data retrieval call binding the contract method 0xcd6923cc.
//
// Solidity: function currentOwnerHash(bytes16 ) view returns(bytes32)
func (_Contract *ContractSession) CurrentOwnerHash(arg0 [16]byte) ([32]byte, error) {
	return _Contract.Contract.CurrentOwnerHash(&_Contract.CallOpts, arg0)
}

// CurrentOwnerHash is a free data retrieval call binding the contract method 0xcd6923cc.
//
// Solidity: function currentOwnerHash(bytes16 ) view returns(bytes32)
func (_Contract *ContractCallerSession) CurrentOwnerHash(arg0 [16]byte) ([32]byte, error) {
	return _Contract.Contract.CurrentOwnerHash(&_Contract.CallOpts, arg0)
}

// GetHistory is a free data retrieval call binding the contract method 0x3b38a2d8.
//
// Solidity: function getHistory(bytes16 _consortiumId) view returns((uint256,bytes32,bytes32)[])
func (_Contract *ContractCaller) GetHistory(opts *bind.CallOpts, _consortiumId [16]byte) ([]ConsortiumRegistryTransferRecord, error) {
	var out []interface{}
	err := _Contract.contract.Call(opts, &out, "getHistory", _consortiumId)

	if err != nil {
		return *new([]ConsortiumRegistryTransferRecord), err
	}

	out0 := *abi.ConvertType(out[0], new([]ConsortiumRegistryTransferRecord)).(*[]ConsortiumRegistryTransferRecord)

	return out0, err

}

// GetHistory is a free data retrieval call binding the contract method 0x3b38a2d8.
//
// Solidity: function getHistory(bytes16 _consortiumId) view returns((uint256,bytes32,bytes32)[])
func (_Contract *ContractSession) GetHistory(_consortiumId [16]byte) ([]ConsortiumRegistryTransferRecord, error) {
	return _Contract.Contract.GetHistory(&_Contract.CallOpts, _consortiumId)
}

// GetHistory is a free data retrieval call binding the contract method 0x3b38a2d8.
//
// Solidity: function getHistory(bytes16 _consortiumId) view returns((uint256,bytes32,bytes32)[])
func (_Contract *ContractCallerSession) GetHistory(_consortiumId [16]byte) ([]ConsortiumRegistryTransferRecord, error) {
	return _Contract.Contract.GetHistory(&_Contract.CallOpts, _consortiumId)
}

// GetHistoryCount is a free data retrieval call binding the contract method 0x6333f3cc.
//
// Solidity: function getHistoryCount(bytes16 _consortiumId) view returns(uint256)
func (_Contract *ContractCaller) GetHistoryCount(opts *bind.CallOpts, _consortiumId [16]byte) (*big.Int, error) {
	var out []interface{}
	err := _Contract.contract.Call(opts, &out, "getHistoryCount", _consortiumId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetHistoryCount is a free data retrieval call binding the contract method 0x6333f3cc.
//
// Solidity: function getHistoryCount(bytes16 _consortiumId) view returns(uint256)
func (_Contract *ContractSession) GetHistoryCount(_consortiumId [16]byte) (*big.Int, error) {
	return _Contract.Contract.GetHistoryCount(&_Contract.CallOpts, _consortiumId)
}

// GetHistoryCount is a free data retrieval call binding the contract method 0x6333f3cc.
//
// Solidity: function getHistoryCount(bytes16 _consortiumId) view returns(uint256)
func (_Contract *ContractCallerSession) GetHistoryCount(_consortiumId [16]byte) (*big.Int, error) {
	return _Contract.Contract.GetHistoryCount(&_Contract.CallOpts, _consortiumId)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Contract *ContractCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Contract.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Contract *ContractSession) Owner() (common.Address, error) {
	return _Contract.Contract.Owner(&_Contract.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Contract *ContractCallerSession) Owner() (common.Address, error) {
	return _Contract.Contract.Owner(&_Contract.CallOpts)
}

// TransferHistory is a free data retrieval call binding the contract method 0xbf12e825.
//
// Solidity: function transferHistory(bytes16 , uint256 ) view returns(uint256 timestamp, bytes32 previousOwnerHash, bytes32 transactionMetaHash)
func (_Contract *ContractCaller) TransferHistory(opts *bind.CallOpts, arg0 [16]byte, arg1 *big.Int) (struct {
	Timestamp           *big.Int
	PreviousOwnerHash   [32]byte
	TransactionMetaHash [32]byte
}, error) {
	var out []interface{}
	err := _Contract.contract.Call(opts, &out, "transferHistory", arg0, arg1)

	outstruct := new(struct {
		Timestamp           *big.Int
		PreviousOwnerHash   [32]byte
		TransactionMetaHash [32]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Timestamp = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.PreviousOwnerHash = *abi.ConvertType(out[1], new([32]byte)).(*[32]byte)
	outstruct.TransactionMetaHash = *abi.ConvertType(out[2], new([32]byte)).(*[32]byte)

	return *outstruct, err

}

// TransferHistory is a free data retrieval call binding the contract method 0xbf12e825.
//
// Solidity: function transferHistory(bytes16 , uint256 ) view returns(uint256 timestamp, bytes32 previousOwnerHash, bytes32 transactionMetaHash)
func (_Contract *ContractSession) TransferHistory(arg0 [16]byte, arg1 *big.Int) (struct {
	Timestamp           *big.Int
	PreviousOwnerHash   [32]byte
	TransactionMetaHash [32]byte
}, error) {
	return _Contract.Contract.TransferHistory(&_Contract.CallOpts, arg0, arg1)
}

// TransferHistory is a free data retrieval call binding the contract method 0xbf12e825.
//
// Solidity: function transferHistory(bytes16 , uint256 ) view returns(uint256 timestamp, bytes32 previousOwnerHash, bytes32 transactionMetaHash)
func (_Contract *ContractCallerSession) TransferHistory(arg0 [16]byte, arg1 *big.Int) (struct {
	Timestamp           *big.Int
	PreviousOwnerHash   [32]byte
	TransactionMetaHash [32]byte
}, error) {
	return _Contract.Contract.TransferHistory(&_Contract.CallOpts, arg0, arg1)
}

// RegisterConsortium is a paid mutator transaction binding the contract method 0xabcace22.
//
// Solidity: function registerConsortium(bytes16 _consortiumId, bytes32 _ownerHash) returns()
func (_Contract *ContractTransactor) RegisterConsortium(opts *bind.TransactOpts, _consortiumId [16]byte, _ownerHash [32]byte) (*types.Transaction, error) {
	return _Contract.contract.Transact(opts, "registerConsortium", _consortiumId, _ownerHash)
}

// RegisterConsortium is a paid mutator transaction binding the contract method 0xabcace22.
//
// Solidity: function registerConsortium(bytes16 _consortiumId, bytes32 _ownerHash) returns()
func (_Contract *ContractSession) RegisterConsortium(_consortiumId [16]byte, _ownerHash [32]byte) (*types.Transaction, error) {
	return _Contract.Contract.RegisterConsortium(&_Contract.TransactOpts, _consortiumId, _ownerHash)
}

// RegisterConsortium is a paid mutator transaction binding the contract method 0xabcace22.
//
// Solidity: function registerConsortium(bytes16 _consortiumId, bytes32 _ownerHash) returns()
func (_Contract *ContractTransactorSession) RegisterConsortium(_consortiumId [16]byte, _ownerHash [32]byte) (*types.Transaction, error) {
	return _Contract.Contract.RegisterConsortium(&_Contract.TransactOpts, _consortiumId, _ownerHash)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Contract *ContractTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Contract.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Contract *ContractSession) RenounceOwnership() (*types.Transaction, error) {
	return _Contract.Contract.RenounceOwnership(&_Contract.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Contract *ContractTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _Contract.Contract.RenounceOwnership(&_Contract.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0x4836177e.
//
// Solidity: function transferOwnership(bytes16 _consortiumId, bytes32 _newOwnerHash, bytes32 _metaHash) returns()
func (_Contract *ContractTransactor) TransferOwnership(opts *bind.TransactOpts, _consortiumId [16]byte, _newOwnerHash [32]byte, _metaHash [32]byte) (*types.Transaction, error) {
	return _Contract.contract.Transact(opts, "transferOwnership", _consortiumId, _newOwnerHash, _metaHash)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0x4836177e.
//
// Solidity: function transferOwnership(bytes16 _consortiumId, bytes32 _newOwnerHash, bytes32 _metaHash) returns()
func (_Contract *ContractSession) TransferOwnership(_consortiumId [16]byte, _newOwnerHash [32]byte, _metaHash [32]byte) (*types.Transaction, error) {
	return _Contract.Contract.TransferOwnership(&_Contract.TransactOpts, _consortiumId, _newOwnerHash, _metaHash)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0x4836177e.
//
// Solidity: function transferOwnership(bytes16 _consortiumId, bytes32 _newOwnerHash, bytes32 _metaHash) returns()
func (_Contract *ContractTransactorSession) TransferOwnership(_consortiumId [16]byte, _newOwnerHash [32]byte, _metaHash [32]byte) (*types.Transaction, error) {
	return _Contract.Contract.TransferOwnership(&_Contract.TransactOpts, _consortiumId, _newOwnerHash, _metaHash)
}

// TransferOwnership0 is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Contract *ContractTransactor) TransferOwnership0(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _Contract.contract.Transact(opts, "transferOwnership0", newOwner)
}

// TransferOwnership0 is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Contract *ContractSession) TransferOwnership0(newOwner common.Address) (*types.Transaction, error) {
	return _Contract.Contract.TransferOwnership0(&_Contract.TransactOpts, newOwner)
}

// TransferOwnership0 is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Contract *ContractTransactorSession) TransferOwnership0(newOwner common.Address) (*types.Transaction, error) {
	return _Contract.Contract.TransferOwnership0(&_Contract.TransactOpts, newOwner)
}

// ContractConsortiumRegisteredIterator is returned from FilterConsortiumRegistered and is used to iterate over the raw logs and unpacked data for ConsortiumRegistered events raised by the Contract contract.
type ContractConsortiumRegisteredIterator struct {
	Event *ContractConsortiumRegistered // Event containing the contract specifics and raw log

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
func (it *ContractConsortiumRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ContractConsortiumRegistered)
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
		it.Event = new(ContractConsortiumRegistered)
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
func (it *ContractConsortiumRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ContractConsortiumRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ContractConsortiumRegistered represents a ConsortiumRegistered event raised by the Contract contract.
type ContractConsortiumRegistered struct {
	ConsortiumId [16]byte
	OwnerHash    [32]byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterConsortiumRegistered is a free log retrieval operation binding the contract event 0x4b5f645f5809f446f6ced81a2eb7a9655944cabbdc3da8a7b40650b2e322f5df.
//
// Solidity: event ConsortiumRegistered(bytes16 indexed consortiumId, bytes32 ownerHash)
func (_Contract *ContractFilterer) FilterConsortiumRegistered(opts *bind.FilterOpts, consortiumId [][16]byte) (*ContractConsortiumRegisteredIterator, error) {

	var consortiumIdRule []interface{}
	for _, consortiumIdItem := range consortiumId {
		consortiumIdRule = append(consortiumIdRule, consortiumIdItem)
	}

	logs, sub, err := _Contract.contract.FilterLogs(opts, "ConsortiumRegistered", consortiumIdRule)
	if err != nil {
		return nil, err
	}
	return &ContractConsortiumRegisteredIterator{contract: _Contract.contract, event: "ConsortiumRegistered", logs: logs, sub: sub}, nil
}

// WatchConsortiumRegistered is a free log subscription operation binding the contract event 0x4b5f645f5809f446f6ced81a2eb7a9655944cabbdc3da8a7b40650b2e322f5df.
//
// Solidity: event ConsortiumRegistered(bytes16 indexed consortiumId, bytes32 ownerHash)
func (_Contract *ContractFilterer) WatchConsortiumRegistered(opts *bind.WatchOpts, sink chan<- *ContractConsortiumRegistered, consortiumId [][16]byte) (event.Subscription, error) {

	var consortiumIdRule []interface{}
	for _, consortiumIdItem := range consortiumId {
		consortiumIdRule = append(consortiumIdRule, consortiumIdItem)
	}

	logs, sub, err := _Contract.contract.WatchLogs(opts, "ConsortiumRegistered", consortiumIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ContractConsortiumRegistered)
				if err := _Contract.contract.UnpackLog(event, "ConsortiumRegistered", log); err != nil {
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

// ParseConsortiumRegistered is a log parse operation binding the contract event 0x4b5f645f5809f446f6ced81a2eb7a9655944cabbdc3da8a7b40650b2e322f5df.
//
// Solidity: event ConsortiumRegistered(bytes16 indexed consortiumId, bytes32 ownerHash)
func (_Contract *ContractFilterer) ParseConsortiumRegistered(log types.Log) (*ContractConsortiumRegistered, error) {
	event := new(ContractConsortiumRegistered)
	if err := _Contract.contract.UnpackLog(event, "ConsortiumRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ContractConsortiumTransferredIterator is returned from FilterConsortiumTransferred and is used to iterate over the raw logs and unpacked data for ConsortiumTransferred events raised by the Contract contract.
type ContractConsortiumTransferredIterator struct {
	Event *ContractConsortiumTransferred // Event containing the contract specifics and raw log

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
func (it *ContractConsortiumTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ContractConsortiumTransferred)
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
		it.Event = new(ContractConsortiumTransferred)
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
func (it *ContractConsortiumTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ContractConsortiumTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ContractConsortiumTransferred represents a ConsortiumTransferred event raised by the Contract contract.
type ContractConsortiumTransferred struct {
	ConsortiumId [16]byte
	NewOwnerHash [32]byte
	MetaHash     [32]byte
	Timestamp    *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterConsortiumTransferred is a free log retrieval operation binding the contract event 0xcd3effe7ba140ba46debc2a618afb6e85071cdd3e3d53d1c3cb18de704564365.
//
// Solidity: event ConsortiumTransferred(bytes16 indexed consortiumId, bytes32 indexed newOwnerHash, bytes32 metaHash, uint256 timestamp)
func (_Contract *ContractFilterer) FilterConsortiumTransferred(opts *bind.FilterOpts, consortiumId [][16]byte, newOwnerHash [][32]byte) (*ContractConsortiumTransferredIterator, error) {

	var consortiumIdRule []interface{}
	for _, consortiumIdItem := range consortiumId {
		consortiumIdRule = append(consortiumIdRule, consortiumIdItem)
	}
	var newOwnerHashRule []interface{}
	for _, newOwnerHashItem := range newOwnerHash {
		newOwnerHashRule = append(newOwnerHashRule, newOwnerHashItem)
	}

	logs, sub, err := _Contract.contract.FilterLogs(opts, "ConsortiumTransferred", consortiumIdRule, newOwnerHashRule)
	if err != nil {
		return nil, err
	}
	return &ContractConsortiumTransferredIterator{contract: _Contract.contract, event: "ConsortiumTransferred", logs: logs, sub: sub}, nil
}

// WatchConsortiumTransferred is a free log subscription operation binding the contract event 0xcd3effe7ba140ba46debc2a618afb6e85071cdd3e3d53d1c3cb18de704564365.
//
// Solidity: event ConsortiumTransferred(bytes16 indexed consortiumId, bytes32 indexed newOwnerHash, bytes32 metaHash, uint256 timestamp)
func (_Contract *ContractFilterer) WatchConsortiumTransferred(opts *bind.WatchOpts, sink chan<- *ContractConsortiumTransferred, consortiumId [][16]byte, newOwnerHash [][32]byte) (event.Subscription, error) {

	var consortiumIdRule []interface{}
	for _, consortiumIdItem := range consortiumId {
		consortiumIdRule = append(consortiumIdRule, consortiumIdItem)
	}
	var newOwnerHashRule []interface{}
	for _, newOwnerHashItem := range newOwnerHash {
		newOwnerHashRule = append(newOwnerHashRule, newOwnerHashItem)
	}

	logs, sub, err := _Contract.contract.WatchLogs(opts, "ConsortiumTransferred", consortiumIdRule, newOwnerHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ContractConsortiumTransferred)
				if err := _Contract.contract.UnpackLog(event, "ConsortiumTransferred", log); err != nil {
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

// ParseConsortiumTransferred is a log parse operation binding the contract event 0xcd3effe7ba140ba46debc2a618afb6e85071cdd3e3d53d1c3cb18de704564365.
//
// Solidity: event ConsortiumTransferred(bytes16 indexed consortiumId, bytes32 indexed newOwnerHash, bytes32 metaHash, uint256 timestamp)
func (_Contract *ContractFilterer) ParseConsortiumTransferred(log types.Log) (*ContractConsortiumTransferred, error) {
	event := new(ContractConsortiumTransferred)
	if err := _Contract.contract.UnpackLog(event, "ConsortiumTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ContractOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the Contract contract.
type ContractOwnershipTransferredIterator struct {
	Event *ContractOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *ContractOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ContractOwnershipTransferred)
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
		it.Event = new(ContractOwnershipTransferred)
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
func (it *ContractOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ContractOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ContractOwnershipTransferred represents a OwnershipTransferred event raised by the Contract contract.
type ContractOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Contract *ContractFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*ContractOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Contract.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &ContractOwnershipTransferredIterator{contract: _Contract.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Contract *ContractFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *ContractOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Contract.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ContractOwnershipTransferred)
				if err := _Contract.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_Contract *ContractFilterer) ParseOwnershipTransferred(log types.Log) (*ContractOwnershipTransferred, error) {
	event := new(ContractOwnershipTransferred)
	if err := _Contract.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
