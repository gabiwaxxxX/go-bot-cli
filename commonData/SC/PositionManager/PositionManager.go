// Code generated
// This file is a generated binding and any manual changes will be lost.

package PositionManager

import (
	"errors"
	"log"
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

// FeeDistributorFeeDistribution is an auto generated low-level Go binding around an user-defined struct.
type FeeDistributorFeeDistribution struct {
	SwapFee  *big.Int
	Referrer *big.Int
	Protocol *big.Int
	Active   bool
}

// HooksPermissions is an auto generated low-level Go binding around an user-defined struct.
type HooksPermissions struct {
	BeforeInitialize                bool
	AfterInitialize                 bool
	BeforeAddLiquidity              bool
	AfterAddLiquidity               bool
	BeforeRemoveLiquidity           bool
	AfterRemoveLiquidity            bool
	BeforeSwap                      bool
	AfterSwap                       bool
	BeforeDonate                    bool
	AfterDonate                     bool
	BeforeSwapReturnDelta           bool
	AfterSwapReturnDelta            bool
	AfterAddLiquidityReturnDelta    bool
	AfterRemoveLiquidityReturnDelta bool
}

// IPoolManagerModifyLiquidityParams is an auto generated low-level Go binding around an user-defined struct.
type IPoolManagerModifyLiquidityParams struct {
	TickLower      *big.Int
	TickUpper      *big.Int
	LiquidityDelta *big.Int
	Salt           [32]byte
}

// IPoolManagerSwapParams is an auto generated low-level Go binding around an user-defined struct.
type IPoolManagerSwapParams struct {
	ZeroForOne        bool
	AmountSpecified   *big.Int
	SqrtPriceLimitX96 *big.Int
}

// InternalSwapPoolClaimableFees is an auto generated low-level Go binding around an user-defined struct.
type InternalSwapPoolClaimableFees struct {
	Amount0 *big.Int
	Amount1 *big.Int
}

// PoolKey is an auto generated low-level Go binding around an user-defined struct.
type PoolKey struct {
	Currency0   common.Address
	Currency1   common.Address
	Fee         *big.Int
	TickSpacing *big.Int
	Hooks       common.Address
}

// PositionManagerConstructorParams is an auto generated low-level Go binding around an user-defined struct.
type PositionManagerConstructorParams struct {
	NativeToken          common.Address
	PoolManager          common.Address
	FeeDistribution      FeeDistributorFeeDistribution
	InitialPrice         common.Address
	ProtocolOwner        common.Address
	ProtocolFeeRecipient common.Address
	FlayGovernance       common.Address
	FeeExemptions        common.Address
}

// PositionManagerFlaunchParams is an auto generated low-level Go binding around an user-defined struct.
type PositionManagerFlaunchParams struct {
	Name                   string
	Symbol                 string
	TokenUri               string
	InitialTokenFairLaunch *big.Int
	PremineAmount          *big.Int
	Creator                common.Address
	CreatorFeeAllocation   *big.Int
	FlaunchAt              *big.Int
	InitialPriceParams     []byte
	FeeCalculatorParams    []byte
}

// PositionManagerMetaData contains all meta data concerning the PositionManager contract.
var PositionManagerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"nativeToken\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint24\",\"name\":\"swapFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"referrer\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"protocol\",\"type\":\"uint24\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"internalType\":\"structFeeDistributor.FeeDistribution\",\"name\":\"feeDistribution\",\"type\":\"tuple\"},{\"internalType\":\"contractIInitialPrice\",\"name\":\"initialPrice\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"protocolOwner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"protocolFeeRecipient\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"flayGovernance\",\"type\":\"address\"},{\"internalType\":\"contractFeeExemptions\",\"name\":\"feeExemptions\",\"type\":\"address\"}],\"internalType\":\"structPositionManager.ConstructorParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CallerIsNotBidWall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_caller\",\"type\":\"address\"}],\"name\":\"CallerNotCreator\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotBeInitializedDirectly\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotModifyLiquidityDuringFairLaunch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotSellTokenDuringFairLaunch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"HookNotImplemented\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_paid\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_required\",\"type\":\"uint256\"}],\"name\":\"InsufficientFlaunchFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPool\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LockFailure\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NewOwnerIsZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoHandoverRequest\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotPoolManager\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotSelf\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ProtocolFeeInvalid\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"RecipientZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReferrerFeeInvalid\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SwapFeeInvalid\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_flaunchesAt\",\"type\":\"uint256\"}],\"name\":\"TokenNotFlaunched\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Unauthorized\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"}],\"name\":\"UnknownPool\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"_allocation\",\"type\":\"uint24\"}],\"name\":\"CreatorFeeAllocationUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_payee\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_feeCalculator\",\"type\":\"address\"}],\"name\":\"FairLaunchFeeCalculatorUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_feeCalculator\",\"type\":\"address\"}],\"name\":\"FeeCalculatorUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint24\",\"name\":\"swapFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"referrer\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"protocol\",\"type\":\"uint24\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"indexed\":false,\"internalType\":\"structFeeDistributor.FeeDistribution\",\"name\":\"_feeDistribution\",\"type\":\"tuple\"}],\"name\":\"FeeDistributionUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_initialPrice\",\"type\":\"address\"}],\"name\":\"InitialPriceUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pendingOwner\",\"type\":\"address\"}],\"name\":\"OwnershipHandoverCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pendingOwner\",\"type\":\"address\"}],\"name\":\"OwnershipHandoverRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_memecoin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_memecoinTreasury\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_tokenId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"_currencyFlipped\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_flaunchFee\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"tokenUri\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"initialTokenFairLaunch\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"premineAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"creatorFeeAllocation\",\"type\":\"uint24\"},{\"internalType\":\"uint256\",\"name\":\"flaunchAt\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"initialPriceParams\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"feeCalculatorParams\",\"type\":\"bytes\"}],\"indexed\":false,\"internalType\":\"structPositionManager.FlaunchParams\",\"name\":\"_params\",\"type\":\"tuple\"}],\"name\":\"PoolCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"uint24\",\"name\":\"swapFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"referrer\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"protocol\",\"type\":\"uint24\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"indexed\":false,\"internalType\":\"structFeeDistributor.FeeDistribution\",\"name\":\"_feeDistribution\",\"type\":\"tuple\"}],\"name\":\"PoolFeeDistributionUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_donateAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_creatorAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_bidWallAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_governanceAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_protocolAmount\",\"type\":\"uint256\"}],\"name\":\"PoolFeesDistributed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount1\",\"type\":\"uint256\"}],\"name\":\"PoolFeesReceived\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"zeroForOne\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount1\",\"type\":\"uint256\"}],\"name\":\"PoolFeesSwapped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"_premineAmount\",\"type\":\"int256\"}],\"name\":\"PoolPremine\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_flaunchesAt\",\"type\":\"uint256\"}],\"name\":\"PoolScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint160\",\"name\":\"_sqrtPriceX96\",\"type\":\"uint160\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"_tick\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"_protocolFee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"_swapFee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"_liquidity\",\"type\":\"uint128\"}],\"name\":\"PoolStateUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"flAmount0\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"flAmount1\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"flFee0\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"flFee1\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"ispAmount0\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"ispAmount1\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"ispFee0\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"ispFee1\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"uniAmount0\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"uniAmount1\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"uniFee0\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"uniFee1\",\"type\":\"int256\"}],\"name\":\"PoolSwap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_referralEscrow\",\"type\":\"address\"}],\"name\":\"ReferralEscrowUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"ReferrerFeePaid\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"Withdrawal\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_PROTOCOL_ALLOCATION\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MIN_DISTRIBUTE_THRESHOLD\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"actionManager\",\"outputs\":[{\"internalType\":\"contractTreasuryActionManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"_key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"int256\",\"name\":\"liquidityDelta\",\"type\":\"int256\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"internalType\":\"structIPoolManager.ModifyLiquidityParams\",\"name\":\"\",\"type\":\"tuple\"},{\"internalType\":\"BalanceDelta\",\"name\":\"_delta\",\"type\":\"int256\"},{\"internalType\":\"BalanceDelta\",\"name\":\"_feesAccrued\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"afterAddLiquidity\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector_\",\"type\":\"bytes4\"},{\"internalType\":\"BalanceDelta\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"_key\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"_amount0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_amount1\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"afterDonate\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector_\",\"type\":\"bytes4\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"\",\"type\":\"tuple\"},{\"internalType\":\"uint160\",\"name\":\"\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"afterInitialize\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"_key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"int256\",\"name\":\"liquidityDelta\",\"type\":\"int256\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"internalType\":\"structIPoolManager.ModifyLiquidityParams\",\"name\":\"\",\"type\":\"tuple\"},{\"internalType\":\"BalanceDelta\",\"name\":\"_delta\",\"type\":\"int256\"},{\"internalType\":\"BalanceDelta\",\"name\":\"_feesAccrued\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"afterRemoveLiquidity\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector_\",\"type\":\"bytes4\"},{\"internalType\":\"BalanceDelta\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"_key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"zeroForOne\",\"type\":\"bool\"},{\"internalType\":\"int256\",\"name\":\"amountSpecified\",\"type\":\"int256\"},{\"internalType\":\"uint160\",\"name\":\"sqrtPriceLimitX96\",\"type\":\"uint160\"}],\"internalType\":\"structIPoolManager.SwapParams\",\"name\":\"_params\",\"type\":\"tuple\"},{\"internalType\":\"BalanceDelta\",\"name\":\"_delta\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"_hookData\",\"type\":\"bytes\"}],\"name\":\"afterSwap\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector_\",\"type\":\"bytes4\"},{\"internalType\":\"int128\",\"name\":\"hookDeltaUnspecified_\",\"type\":\"int128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_recipient\",\"type\":\"address\"}],\"name\":\"balances\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"_key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"int256\",\"name\":\"liquidityDelta\",\"type\":\"int256\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"internalType\":\"structIPoolManager.ModifyLiquidityParams\",\"name\":\"\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"beforeAddLiquidity\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector_\",\"type\":\"bytes4\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"beforeDonate\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"\",\"type\":\"tuple\"},{\"internalType\":\"uint160\",\"name\":\"\",\"type\":\"uint160\"}],\"name\":\"beforeInitialize\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"_key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"int256\",\"name\":\"liquidityDelta\",\"type\":\"int256\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"internalType\":\"structIPoolManager.ModifyLiquidityParams\",\"name\":\"\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"beforeRemoveLiquidity\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector_\",\"type\":\"bytes4\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"_key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"zeroForOne\",\"type\":\"bool\"},{\"internalType\":\"int256\",\"name\":\"amountSpecified\",\"type\":\"int256\"},{\"internalType\":\"uint160\",\"name\":\"sqrtPriceLimitX96\",\"type\":\"uint160\"}],\"internalType\":\"structIPoolManager.SwapParams\",\"name\":\"_params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"_hookData\",\"type\":\"bytes\"}],\"name\":\"beforeSwap\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector_\",\"type\":\"bytes4\"},{\"internalType\":\"BeforeSwapDelta\",\"name\":\"beforeSwapDelta_\",\"type\":\"int256\"},{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bidWall\",\"outputs\":[{\"internalType\":\"contractBidWall\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cancelOwnershipHandover\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"_key\",\"type\":\"tuple\"}],\"name\":\"closeBidWall\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pendingOwner\",\"type\":\"address\"}],\"name\":\"completeOwnershipHandover\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fairLaunch\",\"outputs\":[{\"internalType\":\"contractFairLaunch\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fairLaunchFeeCalculator\",\"outputs\":[{\"internalType\":\"contractIFeeCalculator\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeCalculator\",\"outputs\":[{\"internalType\":\"contractIFeeCalculator\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeExemptions\",\"outputs\":[{\"internalType\":\"contractFeeExemptions\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"feeSplit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bidWall_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"creator_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocol_\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"tokenUri\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"initialTokenFairLaunch\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"premineAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"creatorFeeAllocation\",\"type\":\"uint24\"},{\"internalType\":\"uint256\",\"name\":\"flaunchAt\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"initialPriceParams\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"feeCalculatorParams\",\"type\":\"bytes\"}],\"internalType\":\"structPositionManager.FlaunchParams\",\"name\":\"_params\",\"type\":\"tuple\"}],\"name\":\"flaunch\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"memecoin_\",\"type\":\"address\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"flaunchContract\",\"outputs\":[{\"internalType\":\"contractIFlaunch\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"}],\"name\":\"flaunchesAt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_flaunchTime\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"flayGovernance\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_isFairLaunch\",\"type\":\"bool\"}],\"name\":\"getFeeCalculator\",\"outputs\":[{\"internalType\":\"contractIFeeCalculator\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_initialPriceParams\",\"type\":\"bytes\"}],\"name\":\"getFlaunchingFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_initialPriceParams\",\"type\":\"bytes\"}],\"name\":\"getFlaunchingMarketCap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getHookPermissions\",\"outputs\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"beforeInitialize\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterInitialize\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"beforeAddLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterAddLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"beforeRemoveLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterRemoveLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"beforeSwap\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterSwap\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"beforeDonate\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterDonate\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"beforeSwapReturnDelta\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterSwapReturnDelta\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterAddLiquidityReturnDelta\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterRemoveLiquidityReturnDelta\",\"type\":\"bool\"}],\"internalType\":\"structHooks.Permissions\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"}],\"name\":\"getPoolFeeDistribution\",\"outputs\":[{\"components\":[{\"internalType\":\"uint24\",\"name\":\"swapFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"referrer\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"protocol\",\"type\":\"uint24\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"internalType\":\"structFeeDistributor.FeeDistribution\",\"name\":\"feeDistribution_\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialPrice\",\"outputs\":[{\"internalType\":\"contractIInitialPrice\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"nativeToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"notifier\",\"outputs\":[{\"internalType\":\"contractNotifier\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"result\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pendingOwner\",\"type\":\"address\"}],\"name\":\"ownershipHandoverExpiresAt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"result\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"_poolKey\",\"type\":\"tuple\"}],\"name\":\"poolFees\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"}],\"internalType\":\"structInternalSwapPool.ClaimableFees\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"poolKey\",\"outputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolManager\",\"outputs\":[{\"internalType\":\"contractIPoolManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"}],\"name\":\"premineInfo\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"amountSpecified\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"blockNumber\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"referralEscrow\",\"outputs\":[{\"internalType\":\"contractReferralEscrow\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"requestOwnershipHandover\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIFeeCalculator\",\"name\":\"_feeCalculator\",\"type\":\"address\"}],\"name\":\"setFairLaunchFeeCalculator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIFeeCalculator\",\"name\":\"_feeCalculator\",\"type\":\"address\"}],\"name\":\"setFeeCalculator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint24\",\"name\":\"swapFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"referrer\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"protocol\",\"type\":\"uint24\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"internalType\":\"structFeeDistributor.FeeDistribution\",\"name\":\"_feeDistribution\",\"type\":\"tuple\"}],\"name\":\"setFeeDistribution\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_flaunchContract\",\"type\":\"address\"}],\"name\":\"setFlaunch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_initialPrice\",\"type\":\"address\"}],\"name\":\"setInitialPrice\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"_poolId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"uint24\",\"name\":\"swapFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"referrer\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"protocol\",\"type\":\"uint24\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"internalType\":\"structFeeDistributor.FeeDistribution\",\"name\":\"_feeDistribution\",\"type\":\"tuple\"}],\"name\":\"setPoolFeeDistribution\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"_protocol\",\"type\":\"uint24\"}],\"name\":\"setProtocolFeeDistribution\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"addresspayable\",\"name\":\"_referralEscrow\",\"type\":\"address\"}],\"name\":\"setReferralEscrow\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"unlockCallback\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_recipient\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_unwrap\",\"type\":\"bool\"}],\"name\":\"withdrawFees\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// PositionManagerABI is the input ABI used to generate the binding from.
// Deprecated: Use PositionManagerMetaData.ABI instead.
var PositionManagerABI = PositionManagerMetaData.ABI

// PositionManager is an auto generated Go binding around an Ethereum contract.
type PositionManager struct {
	PositionManagerCaller     // Read-only binding to the contract
	PositionManagerTransactor // Write-only binding to the contract
	PositionManagerFilterer   // Log filterer for contract events
}

// PositionManagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type PositionManagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PositionManagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PositionManagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PositionManagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PositionManagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PositionManagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PositionManagerSession struct {
	Contract     *PositionManager  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PositionManagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PositionManagerCallerSession struct {
	Contract *PositionManagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// PositionManagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PositionManagerTransactorSession struct {
	Contract     *PositionManagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// PositionManagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type PositionManagerRaw struct {
	Contract *PositionManager // Generic contract binding to access the raw methods on
}

// PositionManagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PositionManagerCallerRaw struct {
	Contract *PositionManagerCaller // Generic read-only contract binding to access the raw methods on
}

// PositionManagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PositionManagerTransactorRaw struct {
	Contract *PositionManagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPositionManager creates a new instance of PositionManager, bound to a specific deployed contract.
func NewPositionManager(address common.Address, backend bind.ContractBackend) (*PositionManager, error) {
	contract, err := bindPositionManager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &PositionManager{PositionManagerCaller: PositionManagerCaller{contract: contract}, PositionManagerTransactor: PositionManagerTransactor{contract: contract}, PositionManagerFilterer: PositionManagerFilterer{contract: contract}}, nil
}

// NewPositionManagerCaller creates a new read-only instance of PositionManager, bound to a specific deployed contract.
func NewPositionManagerCaller(address common.Address, caller bind.ContractCaller) (*PositionManagerCaller, error) {
	contract, err := bindPositionManager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PositionManagerCaller{contract: contract}, nil
}

// NewPositionManagerTransactor creates a new write-only instance of PositionManager, bound to a specific deployed contract.
func NewPositionManagerTransactor(address common.Address, transactor bind.ContractTransactor) (*PositionManagerTransactor, error) {
	contract, err := bindPositionManager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PositionManagerTransactor{contract: contract}, nil
}

// NewPositionManagerFilterer creates a new log filterer instance of PositionManager, bound to a specific deployed contract.
func NewPositionManagerFilterer(address common.Address, filterer bind.ContractFilterer) (*PositionManagerFilterer, error) {
	contract, err := bindPositionManager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PositionManagerFilterer{contract: contract}, nil
}

// bindPositionManager binds a generic wrapper to an already deployed contract.
func bindPositionManager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PositionManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PositionManager *PositionManagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PositionManager.Contract.PositionManagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PositionManager *PositionManagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PositionManager.Contract.PositionManagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PositionManager *PositionManagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PositionManager.Contract.PositionManagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PositionManager *PositionManagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PositionManager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PositionManager *PositionManagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PositionManager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PositionManager *PositionManagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PositionManager.Contract.contract.Transact(opts, method, params...)
}

// MAXPROTOCOLALLOCATION is a free data retrieval call binding the contract method 0xc29c945b.
//
// Solidity: function MAX_PROTOCOL_ALLOCATION() view returns(uint24)
func (_PositionManager *PositionManagerCaller) MAXPROTOCOLALLOCATION(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "MAX_PROTOCOL_ALLOCATION")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXPROTOCOLALLOCATION is a free data retrieval call binding the contract method 0xc29c945b.
//
// Solidity: function MAX_PROTOCOL_ALLOCATION() view returns(uint24)
func (_PositionManager *PositionManagerSession) MAXPROTOCOLALLOCATION() (*big.Int, error) {
	return _PositionManager.Contract.MAXPROTOCOLALLOCATION(&_PositionManager.CallOpts)
}

// MAXPROTOCOLALLOCATION is a free data retrieval call binding the contract method 0xc29c945b.
//
// Solidity: function MAX_PROTOCOL_ALLOCATION() view returns(uint24)
func (_PositionManager *PositionManagerCallerSession) MAXPROTOCOLALLOCATION() (*big.Int, error) {
	return _PositionManager.Contract.MAXPROTOCOLALLOCATION(&_PositionManager.CallOpts)
}

// MINDISTRIBUTETHRESHOLD is a free data retrieval call binding the contract method 0x299d532e.
//
// Solidity: function MIN_DISTRIBUTE_THRESHOLD() view returns(uint256)
func (_PositionManager *PositionManagerCaller) MINDISTRIBUTETHRESHOLD(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "MIN_DISTRIBUTE_THRESHOLD")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINDISTRIBUTETHRESHOLD is a free data retrieval call binding the contract method 0x299d532e.
//
// Solidity: function MIN_DISTRIBUTE_THRESHOLD() view returns(uint256)
func (_PositionManager *PositionManagerSession) MINDISTRIBUTETHRESHOLD() (*big.Int, error) {
	return _PositionManager.Contract.MINDISTRIBUTETHRESHOLD(&_PositionManager.CallOpts)
}

// MINDISTRIBUTETHRESHOLD is a free data retrieval call binding the contract method 0x299d532e.
//
// Solidity: function MIN_DISTRIBUTE_THRESHOLD() view returns(uint256)
func (_PositionManager *PositionManagerCallerSession) MINDISTRIBUTETHRESHOLD() (*big.Int, error) {
	return _PositionManager.Contract.MINDISTRIBUTETHRESHOLD(&_PositionManager.CallOpts)
}

// ActionManager is a free data retrieval call binding the contract method 0x75d252a5.
//
// Solidity: function actionManager() view returns(address)
func (_PositionManager *PositionManagerCaller) ActionManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "actionManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ActionManager is a free data retrieval call binding the contract method 0x75d252a5.
//
// Solidity: function actionManager() view returns(address)
func (_PositionManager *PositionManagerSession) ActionManager() (common.Address, error) {
	return _PositionManager.Contract.ActionManager(&_PositionManager.CallOpts)
}

// ActionManager is a free data retrieval call binding the contract method 0x75d252a5.
//
// Solidity: function actionManager() view returns(address)
func (_PositionManager *PositionManagerCallerSession) ActionManager() (common.Address, error) {
	return _PositionManager.Contract.ActionManager(&_PositionManager.CallOpts)
}

// Balances is a free data retrieval call binding the contract method 0x27e235e3.
//
// Solidity: function balances(address _recipient) view returns(uint256 _amount)
func (_PositionManager *PositionManagerCaller) Balances(opts *bind.CallOpts, _recipient common.Address) (*big.Int, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "balances", _recipient)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Balances is a free data retrieval call binding the contract method 0x27e235e3.
//
// Solidity: function balances(address _recipient) view returns(uint256 _amount)
func (_PositionManager *PositionManagerSession) Balances(_recipient common.Address) (*big.Int, error) {
	return _PositionManager.Contract.Balances(&_PositionManager.CallOpts, _recipient)
}

// Balances is a free data retrieval call binding the contract method 0x27e235e3.
//
// Solidity: function balances(address _recipient) view returns(uint256 _amount)
func (_PositionManager *PositionManagerCallerSession) Balances(_recipient common.Address) (*big.Int, error) {
	return _PositionManager.Contract.Balances(&_PositionManager.CallOpts, _recipient)
}

// BeforeAddLiquidity is a free data retrieval call binding the contract method 0x259982e5.
//
// Solidity: function beforeAddLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , bytes ) view returns(bytes4 selector_)
func (_PositionManager *PositionManagerCaller) BeforeAddLiquidity(opts *bind.CallOpts, _sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, arg3 []byte) ([4]byte, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "beforeAddLiquidity", _sender, _key, arg2, arg3)

	if err != nil {
		return *new([4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)

	return out0, err

}

// BeforeAddLiquidity is a free data retrieval call binding the contract method 0x259982e5.
//
// Solidity: function beforeAddLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , bytes ) view returns(bytes4 selector_)
func (_PositionManager *PositionManagerSession) BeforeAddLiquidity(_sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, arg3 []byte) ([4]byte, error) {
	return _PositionManager.Contract.BeforeAddLiquidity(&_PositionManager.CallOpts, _sender, _key, arg2, arg3)
}

// BeforeAddLiquidity is a free data retrieval call binding the contract method 0x259982e5.
//
// Solidity: function beforeAddLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , bytes ) view returns(bytes4 selector_)
func (_PositionManager *PositionManagerCallerSession) BeforeAddLiquidity(_sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, arg3 []byte) ([4]byte, error) {
	return _PositionManager.Contract.BeforeAddLiquidity(&_PositionManager.CallOpts, _sender, _key, arg2, arg3)
}

// BeforeInitialize is a free data retrieval call binding the contract method 0xdc98354e.
//
// Solidity: function beforeInitialize(address , (address,address,uint24,int24,address) , uint160 ) view returns(bytes4)
func (_PositionManager *PositionManagerCaller) BeforeInitialize(opts *bind.CallOpts, arg0 common.Address, arg1 PoolKey, arg2 *big.Int) ([4]byte, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "beforeInitialize", arg0, arg1, arg2)

	if err != nil {
		return *new([4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)

	return out0, err

}

// BeforeInitialize is a free data retrieval call binding the contract method 0xdc98354e.
//
// Solidity: function beforeInitialize(address , (address,address,uint24,int24,address) , uint160 ) view returns(bytes4)
func (_PositionManager *PositionManagerSession) BeforeInitialize(arg0 common.Address, arg1 PoolKey, arg2 *big.Int) ([4]byte, error) {
	return _PositionManager.Contract.BeforeInitialize(&_PositionManager.CallOpts, arg0, arg1, arg2)
}

// BeforeInitialize is a free data retrieval call binding the contract method 0xdc98354e.
//
// Solidity: function beforeInitialize(address , (address,address,uint24,int24,address) , uint160 ) view returns(bytes4)
func (_PositionManager *PositionManagerCallerSession) BeforeInitialize(arg0 common.Address, arg1 PoolKey, arg2 *big.Int) ([4]byte, error) {
	return _PositionManager.Contract.BeforeInitialize(&_PositionManager.CallOpts, arg0, arg1, arg2)
}

// BeforeRemoveLiquidity is a free data retrieval call binding the contract method 0x21d0ee70.
//
// Solidity: function beforeRemoveLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , bytes ) view returns(bytes4 selector_)
func (_PositionManager *PositionManagerCaller) BeforeRemoveLiquidity(opts *bind.CallOpts, _sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, arg3 []byte) ([4]byte, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "beforeRemoveLiquidity", _sender, _key, arg2, arg3)

	if err != nil {
		return *new([4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)

	return out0, err

}

// BeforeRemoveLiquidity is a free data retrieval call binding the contract method 0x21d0ee70.
//
// Solidity: function beforeRemoveLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , bytes ) view returns(bytes4 selector_)
func (_PositionManager *PositionManagerSession) BeforeRemoveLiquidity(_sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, arg3 []byte) ([4]byte, error) {
	return _PositionManager.Contract.BeforeRemoveLiquidity(&_PositionManager.CallOpts, _sender, _key, arg2, arg3)
}

// BeforeRemoveLiquidity is a free data retrieval call binding the contract method 0x21d0ee70.
//
// Solidity: function beforeRemoveLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , bytes ) view returns(bytes4 selector_)
func (_PositionManager *PositionManagerCallerSession) BeforeRemoveLiquidity(_sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, arg3 []byte) ([4]byte, error) {
	return _PositionManager.Contract.BeforeRemoveLiquidity(&_PositionManager.CallOpts, _sender, _key, arg2, arg3)
}

// BidWall is a free data retrieval call binding the contract method 0xba3e69b7.
//
// Solidity: function bidWall() view returns(address)
func (_PositionManager *PositionManagerCaller) BidWall(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "bidWall")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BidWall is a free data retrieval call binding the contract method 0xba3e69b7.
//
// Solidity: function bidWall() view returns(address)
func (_PositionManager *PositionManagerSession) BidWall() (common.Address, error) {
	return _PositionManager.Contract.BidWall(&_PositionManager.CallOpts)
}

// BidWall is a free data retrieval call binding the contract method 0xba3e69b7.
//
// Solidity: function bidWall() view returns(address)
func (_PositionManager *PositionManagerCallerSession) BidWall() (common.Address, error) {
	return _PositionManager.Contract.BidWall(&_PositionManager.CallOpts)
}

// FairLaunch is a free data retrieval call binding the contract method 0x94e1cf96.
//
// Solidity: function fairLaunch() view returns(address)
func (_PositionManager *PositionManagerCaller) FairLaunch(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "fairLaunch")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FairLaunch is a free data retrieval call binding the contract method 0x94e1cf96.
//
// Solidity: function fairLaunch() view returns(address)
func (_PositionManager *PositionManagerSession) FairLaunch() (common.Address, error) {
	return _PositionManager.Contract.FairLaunch(&_PositionManager.CallOpts)
}

// FairLaunch is a free data retrieval call binding the contract method 0x94e1cf96.
//
// Solidity: function fairLaunch() view returns(address)
func (_PositionManager *PositionManagerCallerSession) FairLaunch() (common.Address, error) {
	return _PositionManager.Contract.FairLaunch(&_PositionManager.CallOpts)
}

// FairLaunchFeeCalculator is a free data retrieval call binding the contract method 0xa1dd2d91.
//
// Solidity: function fairLaunchFeeCalculator() view returns(address)
func (_PositionManager *PositionManagerCaller) FairLaunchFeeCalculator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "fairLaunchFeeCalculator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FairLaunchFeeCalculator is a free data retrieval call binding the contract method 0xa1dd2d91.
//
// Solidity: function fairLaunchFeeCalculator() view returns(address)
func (_PositionManager *PositionManagerSession) FairLaunchFeeCalculator() (common.Address, error) {
	return _PositionManager.Contract.FairLaunchFeeCalculator(&_PositionManager.CallOpts)
}

// FairLaunchFeeCalculator is a free data retrieval call binding the contract method 0xa1dd2d91.
//
// Solidity: function fairLaunchFeeCalculator() view returns(address)
func (_PositionManager *PositionManagerCallerSession) FairLaunchFeeCalculator() (common.Address, error) {
	return _PositionManager.Contract.FairLaunchFeeCalculator(&_PositionManager.CallOpts)
}

// FeeCalculator is a free data retrieval call binding the contract method 0xb00eb9fe.
//
// Solidity: function feeCalculator() view returns(address)
func (_PositionManager *PositionManagerCaller) FeeCalculator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "feeCalculator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeCalculator is a free data retrieval call binding the contract method 0xb00eb9fe.
//
// Solidity: function feeCalculator() view returns(address)
func (_PositionManager *PositionManagerSession) FeeCalculator() (common.Address, error) {
	return _PositionManager.Contract.FeeCalculator(&_PositionManager.CallOpts)
}

// FeeCalculator is a free data retrieval call binding the contract method 0xb00eb9fe.
//
// Solidity: function feeCalculator() view returns(address)
func (_PositionManager *PositionManagerCallerSession) FeeCalculator() (common.Address, error) {
	return _PositionManager.Contract.FeeCalculator(&_PositionManager.CallOpts)
}

// FeeExemptions is a free data retrieval call binding the contract method 0x01a2cae8.
//
// Solidity: function feeExemptions() view returns(address)
func (_PositionManager *PositionManagerCaller) FeeExemptions(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "feeExemptions")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeExemptions is a free data retrieval call binding the contract method 0x01a2cae8.
//
// Solidity: function feeExemptions() view returns(address)
func (_PositionManager *PositionManagerSession) FeeExemptions() (common.Address, error) {
	return _PositionManager.Contract.FeeExemptions(&_PositionManager.CallOpts)
}

// FeeExemptions is a free data retrieval call binding the contract method 0x01a2cae8.
//
// Solidity: function feeExemptions() view returns(address)
func (_PositionManager *PositionManagerCallerSession) FeeExemptions() (common.Address, error) {
	return _PositionManager.Contract.FeeExemptions(&_PositionManager.CallOpts)
}

// FeeSplit is a free data retrieval call binding the contract method 0x4875cbb8.
//
// Solidity: function feeSplit(bytes32 _poolId, uint256 _amount) view returns(uint256 bidWall_, uint256 creator_, uint256 protocol_)
func (_PositionManager *PositionManagerCaller) FeeSplit(opts *bind.CallOpts, _poolId [32]byte, _amount *big.Int) (struct {
	BidWall  *big.Int
	Creator  *big.Int
	Protocol *big.Int
}, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "feeSplit", _poolId, _amount)

	outstruct := new(struct {
		BidWall  *big.Int
		Creator  *big.Int
		Protocol *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BidWall = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Creator = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Protocol = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// FeeSplit is a free data retrieval call binding the contract method 0x4875cbb8.
//
// Solidity: function feeSplit(bytes32 _poolId, uint256 _amount) view returns(uint256 bidWall_, uint256 creator_, uint256 protocol_)
func (_PositionManager *PositionManagerSession) FeeSplit(_poolId [32]byte, _amount *big.Int) (struct {
	BidWall  *big.Int
	Creator  *big.Int
	Protocol *big.Int
}, error) {
	return _PositionManager.Contract.FeeSplit(&_PositionManager.CallOpts, _poolId, _amount)
}

// FeeSplit is a free data retrieval call binding the contract method 0x4875cbb8.
//
// Solidity: function feeSplit(bytes32 _poolId, uint256 _amount) view returns(uint256 bidWall_, uint256 creator_, uint256 protocol_)
func (_PositionManager *PositionManagerCallerSession) FeeSplit(_poolId [32]byte, _amount *big.Int) (struct {
	BidWall  *big.Int
	Creator  *big.Int
	Protocol *big.Int
}, error) {
	return _PositionManager.Contract.FeeSplit(&_PositionManager.CallOpts, _poolId, _amount)
}

// FlaunchContract is a free data retrieval call binding the contract method 0x84aa1da0.
//
// Solidity: function flaunchContract() view returns(address)
func (_PositionManager *PositionManagerCaller) FlaunchContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "flaunchContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FlaunchContract is a free data retrieval call binding the contract method 0x84aa1da0.
//
// Solidity: function flaunchContract() view returns(address)
func (_PositionManager *PositionManagerSession) FlaunchContract() (common.Address, error) {
	return _PositionManager.Contract.FlaunchContract(&_PositionManager.CallOpts)
}

// FlaunchContract is a free data retrieval call binding the contract method 0x84aa1da0.
//
// Solidity: function flaunchContract() view returns(address)
func (_PositionManager *PositionManagerCallerSession) FlaunchContract() (common.Address, error) {
	return _PositionManager.Contract.FlaunchContract(&_PositionManager.CallOpts)
}

// FlaunchesAt is a free data retrieval call binding the contract method 0x7907addf.
//
// Solidity: function flaunchesAt(bytes32 _poolId) view returns(uint256 _flaunchTime)
func (_PositionManager *PositionManagerCaller) FlaunchesAt(opts *bind.CallOpts, _poolId [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "flaunchesAt", _poolId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FlaunchesAt is a free data retrieval call binding the contract method 0x7907addf.
//
// Solidity: function flaunchesAt(bytes32 _poolId) view returns(uint256 _flaunchTime)
func (_PositionManager *PositionManagerSession) FlaunchesAt(_poolId [32]byte) (*big.Int, error) {
	return _PositionManager.Contract.FlaunchesAt(&_PositionManager.CallOpts, _poolId)
}

// FlaunchesAt is a free data retrieval call binding the contract method 0x7907addf.
//
// Solidity: function flaunchesAt(bytes32 _poolId) view returns(uint256 _flaunchTime)
func (_PositionManager *PositionManagerCallerSession) FlaunchesAt(_poolId [32]byte) (*big.Int, error) {
	return _PositionManager.Contract.FlaunchesAt(&_PositionManager.CallOpts, _poolId)
}

// FlayGovernance is a free data retrieval call binding the contract method 0xdddfecf5.
//
// Solidity: function flayGovernance() view returns(address)
func (_PositionManager *PositionManagerCaller) FlayGovernance(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "flayGovernance")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FlayGovernance is a free data retrieval call binding the contract method 0xdddfecf5.
//
// Solidity: function flayGovernance() view returns(address)
func (_PositionManager *PositionManagerSession) FlayGovernance() (common.Address, error) {
	return _PositionManager.Contract.FlayGovernance(&_PositionManager.CallOpts)
}

// FlayGovernance is a free data retrieval call binding the contract method 0xdddfecf5.
//
// Solidity: function flayGovernance() view returns(address)
func (_PositionManager *PositionManagerCallerSession) FlayGovernance() (common.Address, error) {
	return _PositionManager.Contract.FlayGovernance(&_PositionManager.CallOpts)
}

// GetFeeCalculator is a free data retrieval call binding the contract method 0x71c4ddb0.
//
// Solidity: function getFeeCalculator(bool _isFairLaunch) view returns(address)
func (_PositionManager *PositionManagerCaller) GetFeeCalculator(opts *bind.CallOpts, _isFairLaunch bool) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "getFeeCalculator", _isFairLaunch)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetFeeCalculator is a free data retrieval call binding the contract method 0x71c4ddb0.
//
// Solidity: function getFeeCalculator(bool _isFairLaunch) view returns(address)
func (_PositionManager *PositionManagerSession) GetFeeCalculator(_isFairLaunch bool) (common.Address, error) {
	return _PositionManager.Contract.GetFeeCalculator(&_PositionManager.CallOpts, _isFairLaunch)
}

// GetFeeCalculator is a free data retrieval call binding the contract method 0x71c4ddb0.
//
// Solidity: function getFeeCalculator(bool _isFairLaunch) view returns(address)
func (_PositionManager *PositionManagerCallerSession) GetFeeCalculator(_isFairLaunch bool) (common.Address, error) {
	return _PositionManager.Contract.GetFeeCalculator(&_PositionManager.CallOpts, _isFairLaunch)
}

// GetFlaunchingFee is a free data retrieval call binding the contract method 0xec876d71.
//
// Solidity: function getFlaunchingFee(bytes _initialPriceParams) view returns(uint256)
func (_PositionManager *PositionManagerCaller) GetFlaunchingFee(opts *bind.CallOpts, _initialPriceParams []byte) (*big.Int, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "getFlaunchingFee", _initialPriceParams)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFlaunchingFee is a free data retrieval call binding the contract method 0xec876d71.
//
// Solidity: function getFlaunchingFee(bytes _initialPriceParams) view returns(uint256)
func (_PositionManager *PositionManagerSession) GetFlaunchingFee(_initialPriceParams []byte) (*big.Int, error) {
	return _PositionManager.Contract.GetFlaunchingFee(&_PositionManager.CallOpts, _initialPriceParams)
}

// GetFlaunchingFee is a free data retrieval call binding the contract method 0xec876d71.
//
// Solidity: function getFlaunchingFee(bytes _initialPriceParams) view returns(uint256)
func (_PositionManager *PositionManagerCallerSession) GetFlaunchingFee(_initialPriceParams []byte) (*big.Int, error) {
	return _PositionManager.Contract.GetFlaunchingFee(&_PositionManager.CallOpts, _initialPriceParams)
}

// GetFlaunchingMarketCap is a free data retrieval call binding the contract method 0xff3575e4.
//
// Solidity: function getFlaunchingMarketCap(bytes _initialPriceParams) view returns(uint256)
func (_PositionManager *PositionManagerCaller) GetFlaunchingMarketCap(opts *bind.CallOpts, _initialPriceParams []byte) (*big.Int, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "getFlaunchingMarketCap", _initialPriceParams)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFlaunchingMarketCap is a free data retrieval call binding the contract method 0xff3575e4.
//
// Solidity: function getFlaunchingMarketCap(bytes _initialPriceParams) view returns(uint256)
func (_PositionManager *PositionManagerSession) GetFlaunchingMarketCap(_initialPriceParams []byte) (*big.Int, error) {
	return _PositionManager.Contract.GetFlaunchingMarketCap(&_PositionManager.CallOpts, _initialPriceParams)
}

// GetFlaunchingMarketCap is a free data retrieval call binding the contract method 0xff3575e4.
//
// Solidity: function getFlaunchingMarketCap(bytes _initialPriceParams) view returns(uint256)
func (_PositionManager *PositionManagerCallerSession) GetFlaunchingMarketCap(_initialPriceParams []byte) (*big.Int, error) {
	return _PositionManager.Contract.GetFlaunchingMarketCap(&_PositionManager.CallOpts, _initialPriceParams)
}

// GetHookPermissions is a free data retrieval call binding the contract method 0xc4e833ce.
//
// Solidity: function getHookPermissions() pure returns((bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool))
func (_PositionManager *PositionManagerCaller) GetHookPermissions(opts *bind.CallOpts) (HooksPermissions, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "getHookPermissions")

	if err != nil {
		return *new(HooksPermissions), err
	}

	out0 := *abi.ConvertType(out[0], new(HooksPermissions)).(*HooksPermissions)

	return out0, err

}

// GetHookPermissions is a free data retrieval call binding the contract method 0xc4e833ce.
//
// Solidity: function getHookPermissions() pure returns((bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool))
func (_PositionManager *PositionManagerSession) GetHookPermissions() (HooksPermissions, error) {
	return _PositionManager.Contract.GetHookPermissions(&_PositionManager.CallOpts)
}

// GetHookPermissions is a free data retrieval call binding the contract method 0xc4e833ce.
//
// Solidity: function getHookPermissions() pure returns((bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool))
func (_PositionManager *PositionManagerCallerSession) GetHookPermissions() (HooksPermissions, error) {
	return _PositionManager.Contract.GetHookPermissions(&_PositionManager.CallOpts)
}

// GetPoolFeeDistribution is a free data retrieval call binding the contract method 0xb3b42795.
//
// Solidity: function getPoolFeeDistribution(bytes32 _poolId) view returns((uint24,uint24,uint24,bool) feeDistribution_)
func (_PositionManager *PositionManagerCaller) GetPoolFeeDistribution(opts *bind.CallOpts, _poolId [32]byte) (FeeDistributorFeeDistribution, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "getPoolFeeDistribution", _poolId)

	if err != nil {
		return *new(FeeDistributorFeeDistribution), err
	}

	out0 := *abi.ConvertType(out[0], new(FeeDistributorFeeDistribution)).(*FeeDistributorFeeDistribution)

	return out0, err

}

// GetPoolFeeDistribution is a free data retrieval call binding the contract method 0xb3b42795.
//
// Solidity: function getPoolFeeDistribution(bytes32 _poolId) view returns((uint24,uint24,uint24,bool) feeDistribution_)
func (_PositionManager *PositionManagerSession) GetPoolFeeDistribution(_poolId [32]byte) (FeeDistributorFeeDistribution, error) {
	return _PositionManager.Contract.GetPoolFeeDistribution(&_PositionManager.CallOpts, _poolId)
}

// GetPoolFeeDistribution is a free data retrieval call binding the contract method 0xb3b42795.
//
// Solidity: function getPoolFeeDistribution(bytes32 _poolId) view returns((uint24,uint24,uint24,bool) feeDistribution_)
func (_PositionManager *PositionManagerCallerSession) GetPoolFeeDistribution(_poolId [32]byte) (FeeDistributorFeeDistribution, error) {
	return _PositionManager.Contract.GetPoolFeeDistribution(&_PositionManager.CallOpts, _poolId)
}

// InitialPrice is a free data retrieval call binding the contract method 0x1d0806ae.
//
// Solidity: function initialPrice() view returns(address)
func (_PositionManager *PositionManagerCaller) InitialPrice(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "initialPrice")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// InitialPrice is a free data retrieval call binding the contract method 0x1d0806ae.
//
// Solidity: function initialPrice() view returns(address)
func (_PositionManager *PositionManagerSession) InitialPrice() (common.Address, error) {
	return _PositionManager.Contract.InitialPrice(&_PositionManager.CallOpts)
}

// InitialPrice is a free data retrieval call binding the contract method 0x1d0806ae.
//
// Solidity: function initialPrice() view returns(address)
func (_PositionManager *PositionManagerCallerSession) InitialPrice() (common.Address, error) {
	return _PositionManager.Contract.InitialPrice(&_PositionManager.CallOpts)
}

// NativeToken is a free data retrieval call binding the contract method 0xe1758bd8.
//
// Solidity: function nativeToken() view returns(address)
func (_PositionManager *PositionManagerCaller) NativeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "nativeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NativeToken is a free data retrieval call binding the contract method 0xe1758bd8.
//
// Solidity: function nativeToken() view returns(address)
func (_PositionManager *PositionManagerSession) NativeToken() (common.Address, error) {
	return _PositionManager.Contract.NativeToken(&_PositionManager.CallOpts)
}

// NativeToken is a free data retrieval call binding the contract method 0xe1758bd8.
//
// Solidity: function nativeToken() view returns(address)
func (_PositionManager *PositionManagerCallerSession) NativeToken() (common.Address, error) {
	return _PositionManager.Contract.NativeToken(&_PositionManager.CallOpts)
}

// Notifier is a free data retrieval call binding the contract method 0x09276ea4.
//
// Solidity: function notifier() view returns(address)
func (_PositionManager *PositionManagerCaller) Notifier(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "notifier")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Notifier is a free data retrieval call binding the contract method 0x09276ea4.
//
// Solidity: function notifier() view returns(address)
func (_PositionManager *PositionManagerSession) Notifier() (common.Address, error) {
	return _PositionManager.Contract.Notifier(&_PositionManager.CallOpts)
}

// Notifier is a free data retrieval call binding the contract method 0x09276ea4.
//
// Solidity: function notifier() view returns(address)
func (_PositionManager *PositionManagerCallerSession) Notifier() (common.Address, error) {
	return _PositionManager.Contract.Notifier(&_PositionManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address result)
func (_PositionManager *PositionManagerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address result)
func (_PositionManager *PositionManagerSession) Owner() (common.Address, error) {
	return _PositionManager.Contract.Owner(&_PositionManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address result)
func (_PositionManager *PositionManagerCallerSession) Owner() (common.Address, error) {
	return _PositionManager.Contract.Owner(&_PositionManager.CallOpts)
}

// OwnershipHandoverExpiresAt is a free data retrieval call binding the contract method 0xfee81cf4.
//
// Solidity: function ownershipHandoverExpiresAt(address pendingOwner) view returns(uint256 result)
func (_PositionManager *PositionManagerCaller) OwnershipHandoverExpiresAt(opts *bind.CallOpts, pendingOwner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "ownershipHandoverExpiresAt", pendingOwner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OwnershipHandoverExpiresAt is a free data retrieval call binding the contract method 0xfee81cf4.
//
// Solidity: function ownershipHandoverExpiresAt(address pendingOwner) view returns(uint256 result)
func (_PositionManager *PositionManagerSession) OwnershipHandoverExpiresAt(pendingOwner common.Address) (*big.Int, error) {
	return _PositionManager.Contract.OwnershipHandoverExpiresAt(&_PositionManager.CallOpts, pendingOwner)
}

// OwnershipHandoverExpiresAt is a free data retrieval call binding the contract method 0xfee81cf4.
//
// Solidity: function ownershipHandoverExpiresAt(address pendingOwner) view returns(uint256 result)
func (_PositionManager *PositionManagerCallerSession) OwnershipHandoverExpiresAt(pendingOwner common.Address) (*big.Int, error) {
	return _PositionManager.Contract.OwnershipHandoverExpiresAt(&_PositionManager.CallOpts, pendingOwner)
}

// PoolFees is a free data retrieval call binding the contract method 0xddb475d5.
//
// Solidity: function poolFees((address,address,uint24,int24,address) _poolKey) view returns((uint256,uint256))
func (_PositionManager *PositionManagerCaller) PoolFees(opts *bind.CallOpts, _poolKey PoolKey) (InternalSwapPoolClaimableFees, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "poolFees", _poolKey)

	if err != nil {
		return *new(InternalSwapPoolClaimableFees), err
	}

	out0 := *abi.ConvertType(out[0], new(InternalSwapPoolClaimableFees)).(*InternalSwapPoolClaimableFees)

	return out0, err

}

// PoolFees is a free data retrieval call binding the contract method 0xddb475d5.
//
// Solidity: function poolFees((address,address,uint24,int24,address) _poolKey) view returns((uint256,uint256))
func (_PositionManager *PositionManagerSession) PoolFees(_poolKey PoolKey) (InternalSwapPoolClaimableFees, error) {
	return _PositionManager.Contract.PoolFees(&_PositionManager.CallOpts, _poolKey)
}

// PoolFees is a free data retrieval call binding the contract method 0xddb475d5.
//
// Solidity: function poolFees((address,address,uint24,int24,address) _poolKey) view returns((uint256,uint256))
func (_PositionManager *PositionManagerCallerSession) PoolFees(_poolKey PoolKey) (InternalSwapPoolClaimableFees, error) {
	return _PositionManager.Contract.PoolFees(&_PositionManager.CallOpts, _poolKey)
}

// PoolKey is a free data retrieval call binding the contract method 0x55d1cb60.
//
// Solidity: function poolKey(address _token) view returns((address,address,uint24,int24,address))
func (_PositionManager *PositionManagerCaller) PoolKey(opts *bind.CallOpts, _token common.Address) (PoolKey, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "poolKey", _token)

	if err != nil {
		return *new(PoolKey), err
	}

	out0 := *abi.ConvertType(out[0], new(PoolKey)).(*PoolKey)

	return out0, err

}

// PoolKey is a free data retrieval call binding the contract method 0x55d1cb60.
//
// Solidity: function poolKey(address _token) view returns((address,address,uint24,int24,address))
func (_PositionManager *PositionManagerSession) PoolKey(_token common.Address) (PoolKey, error) {
	return _PositionManager.Contract.PoolKey(&_PositionManager.CallOpts, _token)
}

// PoolKey is a free data retrieval call binding the contract method 0x55d1cb60.
//
// Solidity: function poolKey(address _token) view returns((address,address,uint24,int24,address))
func (_PositionManager *PositionManagerCallerSession) PoolKey(_token common.Address) (PoolKey, error) {
	return _PositionManager.Contract.PoolKey(&_PositionManager.CallOpts, _token)
}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_PositionManager *PositionManagerCaller) PoolManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "poolManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_PositionManager *PositionManagerSession) PoolManager() (common.Address, error) {
	return _PositionManager.Contract.PoolManager(&_PositionManager.CallOpts)
}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_PositionManager *PositionManagerCallerSession) PoolManager() (common.Address, error) {
	return _PositionManager.Contract.PoolManager(&_PositionManager.CallOpts)
}

// PremineInfo is a free data retrieval call binding the contract method 0x1d61a816.
//
// Solidity: function premineInfo(bytes32 _poolId) view returns(int256 amountSpecified, uint256 blockNumber)
func (_PositionManager *PositionManagerCaller) PremineInfo(opts *bind.CallOpts, _poolId [32]byte) (struct {
	AmountSpecified *big.Int
	BlockNumber     *big.Int
}, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "premineInfo", _poolId)

	outstruct := new(struct {
		AmountSpecified *big.Int
		BlockNumber     *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountSpecified = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.BlockNumber = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// PremineInfo is a free data retrieval call binding the contract method 0x1d61a816.
//
// Solidity: function premineInfo(bytes32 _poolId) view returns(int256 amountSpecified, uint256 blockNumber)
func (_PositionManager *PositionManagerSession) PremineInfo(_poolId [32]byte) (struct {
	AmountSpecified *big.Int
	BlockNumber     *big.Int
}, error) {
	return _PositionManager.Contract.PremineInfo(&_PositionManager.CallOpts, _poolId)
}

// PremineInfo is a free data retrieval call binding the contract method 0x1d61a816.
//
// Solidity: function premineInfo(bytes32 _poolId) view returns(int256 amountSpecified, uint256 blockNumber)
func (_PositionManager *PositionManagerCallerSession) PremineInfo(_poolId [32]byte) (struct {
	AmountSpecified *big.Int
	BlockNumber     *big.Int
}, error) {
	return _PositionManager.Contract.PremineInfo(&_PositionManager.CallOpts, _poolId)
}

// ReferralEscrow is a free data retrieval call binding the contract method 0x8f2bdf75.
//
// Solidity: function referralEscrow() view returns(address)
func (_PositionManager *PositionManagerCaller) ReferralEscrow(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PositionManager.contract.Call(opts, &out, "referralEscrow")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ReferralEscrow is a free data retrieval call binding the contract method 0x8f2bdf75.
//
// Solidity: function referralEscrow() view returns(address)
func (_PositionManager *PositionManagerSession) ReferralEscrow() (common.Address, error) {
	return _PositionManager.Contract.ReferralEscrow(&_PositionManager.CallOpts)
}

// ReferralEscrow is a free data retrieval call binding the contract method 0x8f2bdf75.
//
// Solidity: function referralEscrow() view returns(address)
func (_PositionManager *PositionManagerCallerSession) ReferralEscrow() (common.Address, error) {
	return _PositionManager.Contract.ReferralEscrow(&_PositionManager.CallOpts)
}

// AfterAddLiquidity is a paid mutator transaction binding the contract method 0x9f063efc.
//
// Solidity: function afterAddLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , int256 _delta, int256 _feesAccrued, bytes ) returns(bytes4 selector_, int256)
func (_PositionManager *PositionManagerTransactor) AfterAddLiquidity(opts *bind.TransactOpts, _sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, _delta *big.Int, _feesAccrued *big.Int, arg5 []byte) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "afterAddLiquidity", _sender, _key, arg2, _delta, _feesAccrued, arg5)
}

// AfterAddLiquidity is a paid mutator transaction binding the contract method 0x9f063efc.
//
// Solidity: function afterAddLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , int256 _delta, int256 _feesAccrued, bytes ) returns(bytes4 selector_, int256)
func (_PositionManager *PositionManagerSession) AfterAddLiquidity(_sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, _delta *big.Int, _feesAccrued *big.Int, arg5 []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.AfterAddLiquidity(&_PositionManager.TransactOpts, _sender, _key, arg2, _delta, _feesAccrued, arg5)
}

// AfterAddLiquidity is a paid mutator transaction binding the contract method 0x9f063efc.
//
// Solidity: function afterAddLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , int256 _delta, int256 _feesAccrued, bytes ) returns(bytes4 selector_, int256)
func (_PositionManager *PositionManagerTransactorSession) AfterAddLiquidity(_sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, _delta *big.Int, _feesAccrued *big.Int, arg5 []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.AfterAddLiquidity(&_PositionManager.TransactOpts, _sender, _key, arg2, _delta, _feesAccrued, arg5)
}

// AfterDonate is a paid mutator transaction binding the contract method 0xe1b4af69.
//
// Solidity: function afterDonate(address _sender, (address,address,uint24,int24,address) _key, uint256 _amount0, uint256 _amount1, bytes ) returns(bytes4 selector_)
func (_PositionManager *PositionManagerTransactor) AfterDonate(opts *bind.TransactOpts, _sender common.Address, _key PoolKey, _amount0 *big.Int, _amount1 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "afterDonate", _sender, _key, _amount0, _amount1, arg4)
}

// AfterDonate is a paid mutator transaction binding the contract method 0xe1b4af69.
//
// Solidity: function afterDonate(address _sender, (address,address,uint24,int24,address) _key, uint256 _amount0, uint256 _amount1, bytes ) returns(bytes4 selector_)
func (_PositionManager *PositionManagerSession) AfterDonate(_sender common.Address, _key PoolKey, _amount0 *big.Int, _amount1 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.AfterDonate(&_PositionManager.TransactOpts, _sender, _key, _amount0, _amount1, arg4)
}

// AfterDonate is a paid mutator transaction binding the contract method 0xe1b4af69.
//
// Solidity: function afterDonate(address _sender, (address,address,uint24,int24,address) _key, uint256 _amount0, uint256 _amount1, bytes ) returns(bytes4 selector_)
func (_PositionManager *PositionManagerTransactorSession) AfterDonate(_sender common.Address, _key PoolKey, _amount0 *big.Int, _amount1 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.AfterDonate(&_PositionManager.TransactOpts, _sender, _key, _amount0, _amount1, arg4)
}

// AfterInitialize is a paid mutator transaction binding the contract method 0x6fe7e6eb.
//
// Solidity: function afterInitialize(address , (address,address,uint24,int24,address) , uint160 , int24 ) returns(bytes4)
func (_PositionManager *PositionManagerTransactor) AfterInitialize(opts *bind.TransactOpts, arg0 common.Address, arg1 PoolKey, arg2 *big.Int, arg3 *big.Int) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "afterInitialize", arg0, arg1, arg2, arg3)
}

// AfterInitialize is a paid mutator transaction binding the contract method 0x6fe7e6eb.
//
// Solidity: function afterInitialize(address , (address,address,uint24,int24,address) , uint160 , int24 ) returns(bytes4)
func (_PositionManager *PositionManagerSession) AfterInitialize(arg0 common.Address, arg1 PoolKey, arg2 *big.Int, arg3 *big.Int) (*types.Transaction, error) {
	return _PositionManager.Contract.AfterInitialize(&_PositionManager.TransactOpts, arg0, arg1, arg2, arg3)
}

// AfterInitialize is a paid mutator transaction binding the contract method 0x6fe7e6eb.
//
// Solidity: function afterInitialize(address , (address,address,uint24,int24,address) , uint160 , int24 ) returns(bytes4)
func (_PositionManager *PositionManagerTransactorSession) AfterInitialize(arg0 common.Address, arg1 PoolKey, arg2 *big.Int, arg3 *big.Int) (*types.Transaction, error) {
	return _PositionManager.Contract.AfterInitialize(&_PositionManager.TransactOpts, arg0, arg1, arg2, arg3)
}

// AfterRemoveLiquidity is a paid mutator transaction binding the contract method 0x6c2bbe7e.
//
// Solidity: function afterRemoveLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , int256 _delta, int256 _feesAccrued, bytes ) returns(bytes4 selector_, int256)
func (_PositionManager *PositionManagerTransactor) AfterRemoveLiquidity(opts *bind.TransactOpts, _sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, _delta *big.Int, _feesAccrued *big.Int, arg5 []byte) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "afterRemoveLiquidity", _sender, _key, arg2, _delta, _feesAccrued, arg5)
}

// AfterRemoveLiquidity is a paid mutator transaction binding the contract method 0x6c2bbe7e.
//
// Solidity: function afterRemoveLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , int256 _delta, int256 _feesAccrued, bytes ) returns(bytes4 selector_, int256)
func (_PositionManager *PositionManagerSession) AfterRemoveLiquidity(_sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, _delta *big.Int, _feesAccrued *big.Int, arg5 []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.AfterRemoveLiquidity(&_PositionManager.TransactOpts, _sender, _key, arg2, _delta, _feesAccrued, arg5)
}

// AfterRemoveLiquidity is a paid mutator transaction binding the contract method 0x6c2bbe7e.
//
// Solidity: function afterRemoveLiquidity(address _sender, (address,address,uint24,int24,address) _key, (int24,int24,int256,bytes32) , int256 _delta, int256 _feesAccrued, bytes ) returns(bytes4 selector_, int256)
func (_PositionManager *PositionManagerTransactorSession) AfterRemoveLiquidity(_sender common.Address, _key PoolKey, arg2 IPoolManagerModifyLiquidityParams, _delta *big.Int, _feesAccrued *big.Int, arg5 []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.AfterRemoveLiquidity(&_PositionManager.TransactOpts, _sender, _key, arg2, _delta, _feesAccrued, arg5)
}

// AfterSwap is a paid mutator transaction binding the contract method 0xb47b2fb1.
//
// Solidity: function afterSwap(address _sender, (address,address,uint24,int24,address) _key, (bool,int256,uint160) _params, int256 _delta, bytes _hookData) returns(bytes4 selector_, int128 hookDeltaUnspecified_)
func (_PositionManager *PositionManagerTransactor) AfterSwap(opts *bind.TransactOpts, _sender common.Address, _key PoolKey, _params IPoolManagerSwapParams, _delta *big.Int, _hookData []byte) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "afterSwap", _sender, _key, _params, _delta, _hookData)
}

// AfterSwap is a paid mutator transaction binding the contract method 0xb47b2fb1.
//
// Solidity: function afterSwap(address _sender, (address,address,uint24,int24,address) _key, (bool,int256,uint160) _params, int256 _delta, bytes _hookData) returns(bytes4 selector_, int128 hookDeltaUnspecified_)
func (_PositionManager *PositionManagerSession) AfterSwap(_sender common.Address, _key PoolKey, _params IPoolManagerSwapParams, _delta *big.Int, _hookData []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.AfterSwap(&_PositionManager.TransactOpts, _sender, _key, _params, _delta, _hookData)
}

// AfterSwap is a paid mutator transaction binding the contract method 0xb47b2fb1.
//
// Solidity: function afterSwap(address _sender, (address,address,uint24,int24,address) _key, (bool,int256,uint160) _params, int256 _delta, bytes _hookData) returns(bytes4 selector_, int128 hookDeltaUnspecified_)
func (_PositionManager *PositionManagerTransactorSession) AfterSwap(_sender common.Address, _key PoolKey, _params IPoolManagerSwapParams, _delta *big.Int, _hookData []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.AfterSwap(&_PositionManager.TransactOpts, _sender, _key, _params, _delta, _hookData)
}

// BeforeDonate is a paid mutator transaction binding the contract method 0xb6a8b0fa.
//
// Solidity: function beforeDonate(address , (address,address,uint24,int24,address) , uint256 , uint256 , bytes ) returns(bytes4)
func (_PositionManager *PositionManagerTransactor) BeforeDonate(opts *bind.TransactOpts, arg0 common.Address, arg1 PoolKey, arg2 *big.Int, arg3 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "beforeDonate", arg0, arg1, arg2, arg3, arg4)
}

// BeforeDonate is a paid mutator transaction binding the contract method 0xb6a8b0fa.
//
// Solidity: function beforeDonate(address , (address,address,uint24,int24,address) , uint256 , uint256 , bytes ) returns(bytes4)
func (_PositionManager *PositionManagerSession) BeforeDonate(arg0 common.Address, arg1 PoolKey, arg2 *big.Int, arg3 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.BeforeDonate(&_PositionManager.TransactOpts, arg0, arg1, arg2, arg3, arg4)
}

// BeforeDonate is a paid mutator transaction binding the contract method 0xb6a8b0fa.
//
// Solidity: function beforeDonate(address , (address,address,uint24,int24,address) , uint256 , uint256 , bytes ) returns(bytes4)
func (_PositionManager *PositionManagerTransactorSession) BeforeDonate(arg0 common.Address, arg1 PoolKey, arg2 *big.Int, arg3 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.BeforeDonate(&_PositionManager.TransactOpts, arg0, arg1, arg2, arg3, arg4)
}

// BeforeSwap is a paid mutator transaction binding the contract method 0x575e24b4.
//
// Solidity: function beforeSwap(address _sender, (address,address,uint24,int24,address) _key, (bool,int256,uint160) _params, bytes _hookData) returns(bytes4 selector_, int256 beforeSwapDelta_, uint24)
func (_PositionManager *PositionManagerTransactor) BeforeSwap(opts *bind.TransactOpts, _sender common.Address, _key PoolKey, _params IPoolManagerSwapParams, _hookData []byte) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "beforeSwap", _sender, _key, _params, _hookData)
}

// BeforeSwap is a paid mutator transaction binding the contract method 0x575e24b4.
//
// Solidity: function beforeSwap(address _sender, (address,address,uint24,int24,address) _key, (bool,int256,uint160) _params, bytes _hookData) returns(bytes4 selector_, int256 beforeSwapDelta_, uint24)
func (_PositionManager *PositionManagerSession) BeforeSwap(_sender common.Address, _key PoolKey, _params IPoolManagerSwapParams, _hookData []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.BeforeSwap(&_PositionManager.TransactOpts, _sender, _key, _params, _hookData)
}

// BeforeSwap is a paid mutator transaction binding the contract method 0x575e24b4.
//
// Solidity: function beforeSwap(address _sender, (address,address,uint24,int24,address) _key, (bool,int256,uint160) _params, bytes _hookData) returns(bytes4 selector_, int256 beforeSwapDelta_, uint24)
func (_PositionManager *PositionManagerTransactorSession) BeforeSwap(_sender common.Address, _key PoolKey, _params IPoolManagerSwapParams, _hookData []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.BeforeSwap(&_PositionManager.TransactOpts, _sender, _key, _params, _hookData)
}

// CancelOwnershipHandover is a paid mutator transaction binding the contract method 0x54d1f13d.
//
// Solidity: function cancelOwnershipHandover() payable returns()
func (_PositionManager *PositionManagerTransactor) CancelOwnershipHandover(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "cancelOwnershipHandover")
}

// CancelOwnershipHandover is a paid mutator transaction binding the contract method 0x54d1f13d.
//
// Solidity: function cancelOwnershipHandover() payable returns()
func (_PositionManager *PositionManagerSession) CancelOwnershipHandover() (*types.Transaction, error) {
	return _PositionManager.Contract.CancelOwnershipHandover(&_PositionManager.TransactOpts)
}

// CancelOwnershipHandover is a paid mutator transaction binding the contract method 0x54d1f13d.
//
// Solidity: function cancelOwnershipHandover() payable returns()
func (_PositionManager *PositionManagerTransactorSession) CancelOwnershipHandover() (*types.Transaction, error) {
	return _PositionManager.Contract.CancelOwnershipHandover(&_PositionManager.TransactOpts)
}

// CloseBidWall is a paid mutator transaction binding the contract method 0xad49d66e.
//
// Solidity: function closeBidWall((address,address,uint24,int24,address) _key) returns()
func (_PositionManager *PositionManagerTransactor) CloseBidWall(opts *bind.TransactOpts, _key PoolKey) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "closeBidWall", _key)
}

// CloseBidWall is a paid mutator transaction binding the contract method 0xad49d66e.
//
// Solidity: function closeBidWall((address,address,uint24,int24,address) _key) returns()
func (_PositionManager *PositionManagerSession) CloseBidWall(_key PoolKey) (*types.Transaction, error) {
	return _PositionManager.Contract.CloseBidWall(&_PositionManager.TransactOpts, _key)
}

// CloseBidWall is a paid mutator transaction binding the contract method 0xad49d66e.
//
// Solidity: function closeBidWall((address,address,uint24,int24,address) _key) returns()
func (_PositionManager *PositionManagerTransactorSession) CloseBidWall(_key PoolKey) (*types.Transaction, error) {
	return _PositionManager.Contract.CloseBidWall(&_PositionManager.TransactOpts, _key)
}

// CompleteOwnershipHandover is a paid mutator transaction binding the contract method 0xf04e283e.
//
// Solidity: function completeOwnershipHandover(address pendingOwner) payable returns()
func (_PositionManager *PositionManagerTransactor) CompleteOwnershipHandover(opts *bind.TransactOpts, pendingOwner common.Address) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "completeOwnershipHandover", pendingOwner)
}

// CompleteOwnershipHandover is a paid mutator transaction binding the contract method 0xf04e283e.
//
// Solidity: function completeOwnershipHandover(address pendingOwner) payable returns()
func (_PositionManager *PositionManagerSession) CompleteOwnershipHandover(pendingOwner common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.CompleteOwnershipHandover(&_PositionManager.TransactOpts, pendingOwner)
}

// CompleteOwnershipHandover is a paid mutator transaction binding the contract method 0xf04e283e.
//
// Solidity: function completeOwnershipHandover(address pendingOwner) payable returns()
func (_PositionManager *PositionManagerTransactorSession) CompleteOwnershipHandover(pendingOwner common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.CompleteOwnershipHandover(&_PositionManager.TransactOpts, pendingOwner)
}

// Flaunch is a paid mutator transaction binding the contract method 0x2a12e488.
//
// Solidity: function flaunch((string,string,string,uint256,uint256,address,uint24,uint256,bytes,bytes) _params) payable returns(address memecoin_)
func (_PositionManager *PositionManagerTransactor) Flaunch(opts *bind.TransactOpts, _params PositionManagerFlaunchParams) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "flaunch", _params)
}

// Flaunch is a paid mutator transaction binding the contract method 0x2a12e488.
//
// Solidity: function flaunch((string,string,string,uint256,uint256,address,uint24,uint256,bytes,bytes) _params) payable returns(address memecoin_)
func (_PositionManager *PositionManagerSession) Flaunch(_params PositionManagerFlaunchParams) (*types.Transaction, error) {
	return _PositionManager.Contract.Flaunch(&_PositionManager.TransactOpts, _params)
}

// Flaunch is a paid mutator transaction binding the contract method 0x2a12e488.
//
// Solidity: function flaunch((string,string,string,uint256,uint256,address,uint24,uint256,bytes,bytes) _params) payable returns(address memecoin_)
func (_PositionManager *PositionManagerTransactorSession) Flaunch(_params PositionManagerFlaunchParams) (*types.Transaction, error) {
	return _PositionManager.Contract.Flaunch(&_PositionManager.TransactOpts, _params)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() payable returns()
func (_PositionManager *PositionManagerTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() payable returns()
func (_PositionManager *PositionManagerSession) RenounceOwnership() (*types.Transaction, error) {
	return _PositionManager.Contract.RenounceOwnership(&_PositionManager.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() payable returns()
func (_PositionManager *PositionManagerTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _PositionManager.Contract.RenounceOwnership(&_PositionManager.TransactOpts)
}

// RequestOwnershipHandover is a paid mutator transaction binding the contract method 0x25692962.
//
// Solidity: function requestOwnershipHandover() payable returns()
func (_PositionManager *PositionManagerTransactor) RequestOwnershipHandover(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "requestOwnershipHandover")
}

// RequestOwnershipHandover is a paid mutator transaction binding the contract method 0x25692962.
//
// Solidity: function requestOwnershipHandover() payable returns()
func (_PositionManager *PositionManagerSession) RequestOwnershipHandover() (*types.Transaction, error) {
	return _PositionManager.Contract.RequestOwnershipHandover(&_PositionManager.TransactOpts)
}

// RequestOwnershipHandover is a paid mutator transaction binding the contract method 0x25692962.
//
// Solidity: function requestOwnershipHandover() payable returns()
func (_PositionManager *PositionManagerTransactorSession) RequestOwnershipHandover() (*types.Transaction, error) {
	return _PositionManager.Contract.RequestOwnershipHandover(&_PositionManager.TransactOpts)
}

// SetFairLaunchFeeCalculator is a paid mutator transaction binding the contract method 0x38b1e700.
//
// Solidity: function setFairLaunchFeeCalculator(address _feeCalculator) returns()
func (_PositionManager *PositionManagerTransactor) SetFairLaunchFeeCalculator(opts *bind.TransactOpts, _feeCalculator common.Address) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "setFairLaunchFeeCalculator", _feeCalculator)
}

// SetFairLaunchFeeCalculator is a paid mutator transaction binding the contract method 0x38b1e700.
//
// Solidity: function setFairLaunchFeeCalculator(address _feeCalculator) returns()
func (_PositionManager *PositionManagerSession) SetFairLaunchFeeCalculator(_feeCalculator common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.SetFairLaunchFeeCalculator(&_PositionManager.TransactOpts, _feeCalculator)
}

// SetFairLaunchFeeCalculator is a paid mutator transaction binding the contract method 0x38b1e700.
//
// Solidity: function setFairLaunchFeeCalculator(address _feeCalculator) returns()
func (_PositionManager *PositionManagerTransactorSession) SetFairLaunchFeeCalculator(_feeCalculator common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.SetFairLaunchFeeCalculator(&_PositionManager.TransactOpts, _feeCalculator)
}

// SetFeeCalculator is a paid mutator transaction binding the contract method 0x8c66d04f.
//
// Solidity: function setFeeCalculator(address _feeCalculator) returns()
func (_PositionManager *PositionManagerTransactor) SetFeeCalculator(opts *bind.TransactOpts, _feeCalculator common.Address) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "setFeeCalculator", _feeCalculator)
}

// SetFeeCalculator is a paid mutator transaction binding the contract method 0x8c66d04f.
//
// Solidity: function setFeeCalculator(address _feeCalculator) returns()
func (_PositionManager *PositionManagerSession) SetFeeCalculator(_feeCalculator common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.SetFeeCalculator(&_PositionManager.TransactOpts, _feeCalculator)
}

// SetFeeCalculator is a paid mutator transaction binding the contract method 0x8c66d04f.
//
// Solidity: function setFeeCalculator(address _feeCalculator) returns()
func (_PositionManager *PositionManagerTransactorSession) SetFeeCalculator(_feeCalculator common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.SetFeeCalculator(&_PositionManager.TransactOpts, _feeCalculator)
}

// SetFeeDistribution is a paid mutator transaction binding the contract method 0xd3bff717.
//
// Solidity: function setFeeDistribution((uint24,uint24,uint24,bool) _feeDistribution) returns()
func (_PositionManager *PositionManagerTransactor) SetFeeDistribution(opts *bind.TransactOpts, _feeDistribution FeeDistributorFeeDistribution) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "setFeeDistribution", _feeDistribution)
}

// SetFeeDistribution is a paid mutator transaction binding the contract method 0xd3bff717.
//
// Solidity: function setFeeDistribution((uint24,uint24,uint24,bool) _feeDistribution) returns()
func (_PositionManager *PositionManagerSession) SetFeeDistribution(_feeDistribution FeeDistributorFeeDistribution) (*types.Transaction, error) {
	return _PositionManager.Contract.SetFeeDistribution(&_PositionManager.TransactOpts, _feeDistribution)
}

// SetFeeDistribution is a paid mutator transaction binding the contract method 0xd3bff717.
//
// Solidity: function setFeeDistribution((uint24,uint24,uint24,bool) _feeDistribution) returns()
func (_PositionManager *PositionManagerTransactorSession) SetFeeDistribution(_feeDistribution FeeDistributorFeeDistribution) (*types.Transaction, error) {
	return _PositionManager.Contract.SetFeeDistribution(&_PositionManager.TransactOpts, _feeDistribution)
}

// SetFlaunch is a paid mutator transaction binding the contract method 0xbe721505.
//
// Solidity: function setFlaunch(address _flaunchContract) returns()
func (_PositionManager *PositionManagerTransactor) SetFlaunch(opts *bind.TransactOpts, _flaunchContract common.Address) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "setFlaunch", _flaunchContract)
}

// SetFlaunch is a paid mutator transaction binding the contract method 0xbe721505.
//
// Solidity: function setFlaunch(address _flaunchContract) returns()
func (_PositionManager *PositionManagerSession) SetFlaunch(_flaunchContract common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.SetFlaunch(&_PositionManager.TransactOpts, _flaunchContract)
}

// SetFlaunch is a paid mutator transaction binding the contract method 0xbe721505.
//
// Solidity: function setFlaunch(address _flaunchContract) returns()
func (_PositionManager *PositionManagerTransactorSession) SetFlaunch(_flaunchContract common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.SetFlaunch(&_PositionManager.TransactOpts, _flaunchContract)
}

// SetInitialPrice is a paid mutator transaction binding the contract method 0xdf81740e.
//
// Solidity: function setInitialPrice(address _initialPrice) returns()
func (_PositionManager *PositionManagerTransactor) SetInitialPrice(opts *bind.TransactOpts, _initialPrice common.Address) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "setInitialPrice", _initialPrice)
}

// SetInitialPrice is a paid mutator transaction binding the contract method 0xdf81740e.
//
// Solidity: function setInitialPrice(address _initialPrice) returns()
func (_PositionManager *PositionManagerSession) SetInitialPrice(_initialPrice common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.SetInitialPrice(&_PositionManager.TransactOpts, _initialPrice)
}

// SetInitialPrice is a paid mutator transaction binding the contract method 0xdf81740e.
//
// Solidity: function setInitialPrice(address _initialPrice) returns()
func (_PositionManager *PositionManagerTransactorSession) SetInitialPrice(_initialPrice common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.SetInitialPrice(&_PositionManager.TransactOpts, _initialPrice)
}

// SetPoolFeeDistribution is a paid mutator transaction binding the contract method 0x4ed0f0f5.
//
// Solidity: function setPoolFeeDistribution(bytes32 _poolId, (uint24,uint24,uint24,bool) _feeDistribution) returns()
func (_PositionManager *PositionManagerTransactor) SetPoolFeeDistribution(opts *bind.TransactOpts, _poolId [32]byte, _feeDistribution FeeDistributorFeeDistribution) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "setPoolFeeDistribution", _poolId, _feeDistribution)
}

// SetPoolFeeDistribution is a paid mutator transaction binding the contract method 0x4ed0f0f5.
//
// Solidity: function setPoolFeeDistribution(bytes32 _poolId, (uint24,uint24,uint24,bool) _feeDistribution) returns()
func (_PositionManager *PositionManagerSession) SetPoolFeeDistribution(_poolId [32]byte, _feeDistribution FeeDistributorFeeDistribution) (*types.Transaction, error) {
	return _PositionManager.Contract.SetPoolFeeDistribution(&_PositionManager.TransactOpts, _poolId, _feeDistribution)
}

// SetPoolFeeDistribution is a paid mutator transaction binding the contract method 0x4ed0f0f5.
//
// Solidity: function setPoolFeeDistribution(bytes32 _poolId, (uint24,uint24,uint24,bool) _feeDistribution) returns()
func (_PositionManager *PositionManagerTransactorSession) SetPoolFeeDistribution(_poolId [32]byte, _feeDistribution FeeDistributorFeeDistribution) (*types.Transaction, error) {
	return _PositionManager.Contract.SetPoolFeeDistribution(&_PositionManager.TransactOpts, _poolId, _feeDistribution)
}

// SetProtocolFeeDistribution is a paid mutator transaction binding the contract method 0x2423028c.
//
// Solidity: function setProtocolFeeDistribution(uint24 _protocol) returns()
func (_PositionManager *PositionManagerTransactor) SetProtocolFeeDistribution(opts *bind.TransactOpts, _protocol *big.Int) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "setProtocolFeeDistribution", _protocol)
}

// SetProtocolFeeDistribution is a paid mutator transaction binding the contract method 0x2423028c.
//
// Solidity: function setProtocolFeeDistribution(uint24 _protocol) returns()
func (_PositionManager *PositionManagerSession) SetProtocolFeeDistribution(_protocol *big.Int) (*types.Transaction, error) {
	return _PositionManager.Contract.SetProtocolFeeDistribution(&_PositionManager.TransactOpts, _protocol)
}

// SetProtocolFeeDistribution is a paid mutator transaction binding the contract method 0x2423028c.
//
// Solidity: function setProtocolFeeDistribution(uint24 _protocol) returns()
func (_PositionManager *PositionManagerTransactorSession) SetProtocolFeeDistribution(_protocol *big.Int) (*types.Transaction, error) {
	return _PositionManager.Contract.SetProtocolFeeDistribution(&_PositionManager.TransactOpts, _protocol)
}

// SetReferralEscrow is a paid mutator transaction binding the contract method 0xa87277dd.
//
// Solidity: function setReferralEscrow(address _referralEscrow) returns()
func (_PositionManager *PositionManagerTransactor) SetReferralEscrow(opts *bind.TransactOpts, _referralEscrow common.Address) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "setReferralEscrow", _referralEscrow)
}

// SetReferralEscrow is a paid mutator transaction binding the contract method 0xa87277dd.
//
// Solidity: function setReferralEscrow(address _referralEscrow) returns()
func (_PositionManager *PositionManagerSession) SetReferralEscrow(_referralEscrow common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.SetReferralEscrow(&_PositionManager.TransactOpts, _referralEscrow)
}

// SetReferralEscrow is a paid mutator transaction binding the contract method 0xa87277dd.
//
// Solidity: function setReferralEscrow(address _referralEscrow) returns()
func (_PositionManager *PositionManagerTransactorSession) SetReferralEscrow(_referralEscrow common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.SetReferralEscrow(&_PositionManager.TransactOpts, _referralEscrow)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) payable returns()
func (_PositionManager *PositionManagerTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) payable returns()
func (_PositionManager *PositionManagerSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.TransferOwnership(&_PositionManager.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) payable returns()
func (_PositionManager *PositionManagerTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _PositionManager.Contract.TransferOwnership(&_PositionManager.TransactOpts, newOwner)
}

// UnlockCallback is a paid mutator transaction binding the contract method 0x91dd7346.
//
// Solidity: function unlockCallback(bytes data) returns(bytes)
func (_PositionManager *PositionManagerTransactor) UnlockCallback(opts *bind.TransactOpts, data []byte) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "unlockCallback", data)
}

// UnlockCallback is a paid mutator transaction binding the contract method 0x91dd7346.
//
// Solidity: function unlockCallback(bytes data) returns(bytes)
func (_PositionManager *PositionManagerSession) UnlockCallback(data []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.UnlockCallback(&_PositionManager.TransactOpts, data)
}

// UnlockCallback is a paid mutator transaction binding the contract method 0x91dd7346.
//
// Solidity: function unlockCallback(bytes data) returns(bytes)
func (_PositionManager *PositionManagerTransactorSession) UnlockCallback(data []byte) (*types.Transaction, error) {
	return _PositionManager.Contract.UnlockCallback(&_PositionManager.TransactOpts, data)
}

// WithdrawFees is a paid mutator transaction binding the contract method 0x4c2d94c0.
//
// Solidity: function withdrawFees(address _recipient, bool _unwrap) returns()
func (_PositionManager *PositionManagerTransactor) WithdrawFees(opts *bind.TransactOpts, _recipient common.Address, _unwrap bool) (*types.Transaction, error) {
	return _PositionManager.contract.Transact(opts, "withdrawFees", _recipient, _unwrap)
}

// WithdrawFees is a paid mutator transaction binding the contract method 0x4c2d94c0.
//
// Solidity: function withdrawFees(address _recipient, bool _unwrap) returns()
func (_PositionManager *PositionManagerSession) WithdrawFees(_recipient common.Address, _unwrap bool) (*types.Transaction, error) {
	return _PositionManager.Contract.WithdrawFees(&_PositionManager.TransactOpts, _recipient, _unwrap)
}

// WithdrawFees is a paid mutator transaction binding the contract method 0x4c2d94c0.
//
// Solidity: function withdrawFees(address _recipient, bool _unwrap) returns()
func (_PositionManager *PositionManagerTransactorSession) WithdrawFees(_recipient common.Address, _unwrap bool) (*types.Transaction, error) {
	return _PositionManager.Contract.WithdrawFees(&_PositionManager.TransactOpts, _recipient, _unwrap)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_PositionManager *PositionManagerTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PositionManager.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_PositionManager *PositionManagerSession) Receive() (*types.Transaction, error) {
	return _PositionManager.Contract.Receive(&_PositionManager.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_PositionManager *PositionManagerTransactorSession) Receive() (*types.Transaction, error) {
	return _PositionManager.Contract.Receive(&_PositionManager.TransactOpts)
}

// PositionManagerCreatorFeeAllocationUpdatedIterator is returned from FilterCreatorFeeAllocationUpdated and is used to iterate over the raw logs and unpacked data for CreatorFeeAllocationUpdated events raised by the PositionManager contract.
type PositionManagerCreatorFeeAllocationUpdatedIterator struct {
	Event *PositionManagerCreatorFeeAllocationUpdated // Event containing the contract specifics and raw log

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
func (it *PositionManagerCreatorFeeAllocationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerCreatorFeeAllocationUpdated)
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
		it.Event = new(PositionManagerCreatorFeeAllocationUpdated)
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
func (it *PositionManagerCreatorFeeAllocationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerCreatorFeeAllocationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerCreatorFeeAllocationUpdated represents a CreatorFeeAllocationUpdated event raised by the PositionManager contract.
type PositionManagerCreatorFeeAllocationUpdated struct {
	PoolId     [32]byte
	Allocation *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterCreatorFeeAllocationUpdated is a free log retrieval operation binding the contract event 0x6d9755b9ab4c1e27104da15a9b4589ffe57a1222d13193f2f1354ffde5fee10e.
//
// Solidity: event CreatorFeeAllocationUpdated(bytes32 indexed _poolId, uint24 _allocation)
func (_PositionManager *PositionManagerFilterer) FilterCreatorFeeAllocationUpdated(opts *bind.FilterOpts, _poolId [][32]byte) (*PositionManagerCreatorFeeAllocationUpdatedIterator, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "CreatorFeeAllocationUpdated", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerCreatorFeeAllocationUpdatedIterator{contract: _PositionManager.contract, event: "CreatorFeeAllocationUpdated", logs: logs, sub: sub}, nil
}

// WatchCreatorFeeAllocationUpdated is a free log subscription operation binding the contract event 0x6d9755b9ab4c1e27104da15a9b4589ffe57a1222d13193f2f1354ffde5fee10e.
//
// Solidity: event CreatorFeeAllocationUpdated(bytes32 indexed _poolId, uint24 _allocation)
func (_PositionManager *PositionManagerFilterer) WatchCreatorFeeAllocationUpdated(opts *bind.WatchOpts, sink chan<- *PositionManagerCreatorFeeAllocationUpdated, _poolId [][32]byte) (event.Subscription, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "CreatorFeeAllocationUpdated", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerCreatorFeeAllocationUpdated)
				if err := _PositionManager.contract.UnpackLog(event, "CreatorFeeAllocationUpdated", log); err != nil {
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

// ParseCreatorFeeAllocationUpdated is a log parse operation binding the contract event 0x6d9755b9ab4c1e27104da15a9b4589ffe57a1222d13193f2f1354ffde5fee10e.
//
// Solidity: event CreatorFeeAllocationUpdated(bytes32 indexed _poolId, uint24 _allocation)
func (_PositionManager *PositionManagerFilterer) ParseCreatorFeeAllocationUpdated(log types.Log) (*PositionManagerCreatorFeeAllocationUpdated, error) {
	event := new(PositionManagerCreatorFeeAllocationUpdated)
	if err := _PositionManager.contract.UnpackLog(event, "CreatorFeeAllocationUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the PositionManager contract.
type PositionManagerDepositIterator struct {
	Event *PositionManagerDeposit // Event containing the contract specifics and raw log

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
func (it *PositionManagerDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerDeposit)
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
		it.Event = new(PositionManagerDeposit)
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
func (it *PositionManagerDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerDeposit represents a Deposit event raised by the PositionManager contract.
type PositionManagerDeposit struct {
	PoolId [32]byte
	Payee  common.Address
	Token  common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0xc95ddcaddf83340b68d0d44c01b1703f5d28d0611a3fd87e69d79ba7e2ac21d3.
//
// Solidity: event Deposit(bytes32 indexed _poolId, address _payee, address _token, uint256 _amount)
func (_PositionManager *PositionManagerFilterer) FilterDeposit(opts *bind.FilterOpts, _poolId [][32]byte) (*PositionManagerDepositIterator, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "Deposit", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerDepositIterator{contract: _PositionManager.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0xc95ddcaddf83340b68d0d44c01b1703f5d28d0611a3fd87e69d79ba7e2ac21d3.
//
// Solidity: event Deposit(bytes32 indexed _poolId, address _payee, address _token, uint256 _amount)
func (_PositionManager *PositionManagerFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *PositionManagerDeposit, _poolId [][32]byte) (event.Subscription, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "Deposit", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerDeposit)
				if err := _PositionManager.contract.UnpackLog(event, "Deposit", log); err != nil {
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

// ParseDeposit is a log parse operation binding the contract event 0xc95ddcaddf83340b68d0d44c01b1703f5d28d0611a3fd87e69d79ba7e2ac21d3.
//
// Solidity: event Deposit(bytes32 indexed _poolId, address _payee, address _token, uint256 _amount)
func (_PositionManager *PositionManagerFilterer) ParseDeposit(log types.Log) (*PositionManagerDeposit, error) {
	event := new(PositionManagerDeposit)
	if err := _PositionManager.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerFairLaunchFeeCalculatorUpdatedIterator is returned from FilterFairLaunchFeeCalculatorUpdated and is used to iterate over the raw logs and unpacked data for FairLaunchFeeCalculatorUpdated events raised by the PositionManager contract.
type PositionManagerFairLaunchFeeCalculatorUpdatedIterator struct {
	Event *PositionManagerFairLaunchFeeCalculatorUpdated // Event containing the contract specifics and raw log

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
func (it *PositionManagerFairLaunchFeeCalculatorUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerFairLaunchFeeCalculatorUpdated)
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
		it.Event = new(PositionManagerFairLaunchFeeCalculatorUpdated)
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
func (it *PositionManagerFairLaunchFeeCalculatorUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerFairLaunchFeeCalculatorUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerFairLaunchFeeCalculatorUpdated represents a FairLaunchFeeCalculatorUpdated event raised by the PositionManager contract.
type PositionManagerFairLaunchFeeCalculatorUpdated struct {
	FeeCalculator common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterFairLaunchFeeCalculatorUpdated is a free log retrieval operation binding the contract event 0x87043577396d39ef835a9eb69bb496c219cc61bdd6e718447add3c06b6cc0844.
//
// Solidity: event FairLaunchFeeCalculatorUpdated(address _feeCalculator)
func (_PositionManager *PositionManagerFilterer) FilterFairLaunchFeeCalculatorUpdated(opts *bind.FilterOpts) (*PositionManagerFairLaunchFeeCalculatorUpdatedIterator, error) {

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "FairLaunchFeeCalculatorUpdated")
	if err != nil {
		return nil, err
	}
	return &PositionManagerFairLaunchFeeCalculatorUpdatedIterator{contract: _PositionManager.contract, event: "FairLaunchFeeCalculatorUpdated", logs: logs, sub: sub}, nil
}

// WatchFairLaunchFeeCalculatorUpdated is a free log subscription operation binding the contract event 0x87043577396d39ef835a9eb69bb496c219cc61bdd6e718447add3c06b6cc0844.
//
// Solidity: event FairLaunchFeeCalculatorUpdated(address _feeCalculator)
func (_PositionManager *PositionManagerFilterer) WatchFairLaunchFeeCalculatorUpdated(opts *bind.WatchOpts, sink chan<- *PositionManagerFairLaunchFeeCalculatorUpdated) (event.Subscription, error) {

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "FairLaunchFeeCalculatorUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerFairLaunchFeeCalculatorUpdated)
				if err := _PositionManager.contract.UnpackLog(event, "FairLaunchFeeCalculatorUpdated", log); err != nil {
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

// ParseFairLaunchFeeCalculatorUpdated is a log parse operation binding the contract event 0x87043577396d39ef835a9eb69bb496c219cc61bdd6e718447add3c06b6cc0844.
//
// Solidity: event FairLaunchFeeCalculatorUpdated(address _feeCalculator)
func (_PositionManager *PositionManagerFilterer) ParseFairLaunchFeeCalculatorUpdated(log types.Log) (*PositionManagerFairLaunchFeeCalculatorUpdated, error) {
	event := new(PositionManagerFairLaunchFeeCalculatorUpdated)
	if err := _PositionManager.contract.UnpackLog(event, "FairLaunchFeeCalculatorUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerFeeCalculatorUpdatedIterator is returned from FilterFeeCalculatorUpdated and is used to iterate over the raw logs and unpacked data for FeeCalculatorUpdated events raised by the PositionManager contract.
type PositionManagerFeeCalculatorUpdatedIterator struct {
	Event *PositionManagerFeeCalculatorUpdated // Event containing the contract specifics and raw log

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
func (it *PositionManagerFeeCalculatorUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerFeeCalculatorUpdated)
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
		it.Event = new(PositionManagerFeeCalculatorUpdated)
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
func (it *PositionManagerFeeCalculatorUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerFeeCalculatorUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerFeeCalculatorUpdated represents a FeeCalculatorUpdated event raised by the PositionManager contract.
type PositionManagerFeeCalculatorUpdated struct {
	FeeCalculator common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterFeeCalculatorUpdated is a free log retrieval operation binding the contract event 0x3e762c7e655633ce63121393b9694f9ca1883d14d18f48f1be55e5dc7a9fb6c1.
//
// Solidity: event FeeCalculatorUpdated(address _feeCalculator)
func (_PositionManager *PositionManagerFilterer) FilterFeeCalculatorUpdated(opts *bind.FilterOpts) (*PositionManagerFeeCalculatorUpdatedIterator, error) {

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "FeeCalculatorUpdated")
	if err != nil {
		return nil, err
	}
	return &PositionManagerFeeCalculatorUpdatedIterator{contract: _PositionManager.contract, event: "FeeCalculatorUpdated", logs: logs, sub: sub}, nil
}

// WatchFeeCalculatorUpdated is a free log subscription operation binding the contract event 0x3e762c7e655633ce63121393b9694f9ca1883d14d18f48f1be55e5dc7a9fb6c1.
//
// Solidity: event FeeCalculatorUpdated(address _feeCalculator)
func (_PositionManager *PositionManagerFilterer) WatchFeeCalculatorUpdated(opts *bind.WatchOpts, sink chan<- *PositionManagerFeeCalculatorUpdated) (event.Subscription, error) {

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "FeeCalculatorUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerFeeCalculatorUpdated)
				if err := _PositionManager.contract.UnpackLog(event, "FeeCalculatorUpdated", log); err != nil {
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

// ParseFeeCalculatorUpdated is a log parse operation binding the contract event 0x3e762c7e655633ce63121393b9694f9ca1883d14d18f48f1be55e5dc7a9fb6c1.
//
// Solidity: event FeeCalculatorUpdated(address _feeCalculator)
func (_PositionManager *PositionManagerFilterer) ParseFeeCalculatorUpdated(log types.Log) (*PositionManagerFeeCalculatorUpdated, error) {
	event := new(PositionManagerFeeCalculatorUpdated)
	if err := _PositionManager.contract.UnpackLog(event, "FeeCalculatorUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerFeeDistributionUpdatedIterator is returned from FilterFeeDistributionUpdated and is used to iterate over the raw logs and unpacked data for FeeDistributionUpdated events raised by the PositionManager contract.
type PositionManagerFeeDistributionUpdatedIterator struct {
	Event *PositionManagerFeeDistributionUpdated // Event containing the contract specifics and raw log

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
func (it *PositionManagerFeeDistributionUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerFeeDistributionUpdated)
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
		it.Event = new(PositionManagerFeeDistributionUpdated)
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
func (it *PositionManagerFeeDistributionUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerFeeDistributionUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerFeeDistributionUpdated represents a FeeDistributionUpdated event raised by the PositionManager contract.
type PositionManagerFeeDistributionUpdated struct {
	FeeDistribution FeeDistributorFeeDistribution
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterFeeDistributionUpdated is a free log retrieval operation binding the contract event 0xca7619d8d03127c99378decb6d4c002b5b8b8d60918ea28c2300a7811e7c1300.
//
// Solidity: event FeeDistributionUpdated((uint24,uint24,uint24,bool) _feeDistribution)
func (_PositionManager *PositionManagerFilterer) FilterFeeDistributionUpdated(opts *bind.FilterOpts) (*PositionManagerFeeDistributionUpdatedIterator, error) {

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "FeeDistributionUpdated")
	if err != nil {
		return nil, err
	}
	return &PositionManagerFeeDistributionUpdatedIterator{contract: _PositionManager.contract, event: "FeeDistributionUpdated", logs: logs, sub: sub}, nil
}

// WatchFeeDistributionUpdated is a free log subscription operation binding the contract event 0xca7619d8d03127c99378decb6d4c002b5b8b8d60918ea28c2300a7811e7c1300.
//
// Solidity: event FeeDistributionUpdated((uint24,uint24,uint24,bool) _feeDistribution)
func (_PositionManager *PositionManagerFilterer) WatchFeeDistributionUpdated(opts *bind.WatchOpts, sink chan<- *PositionManagerFeeDistributionUpdated) (event.Subscription, error) {

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "FeeDistributionUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerFeeDistributionUpdated)
				if err := _PositionManager.contract.UnpackLog(event, "FeeDistributionUpdated", log); err != nil {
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

// ParseFeeDistributionUpdated is a log parse operation binding the contract event 0xca7619d8d03127c99378decb6d4c002b5b8b8d60918ea28c2300a7811e7c1300.
//
// Solidity: event FeeDistributionUpdated((uint24,uint24,uint24,bool) _feeDistribution)
func (_PositionManager *PositionManagerFilterer) ParseFeeDistributionUpdated(log types.Log) (*PositionManagerFeeDistributionUpdated, error) {
	event := new(PositionManagerFeeDistributionUpdated)
	if err := _PositionManager.contract.UnpackLog(event, "FeeDistributionUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerInitialPriceUpdatedIterator is returned from FilterInitialPriceUpdated and is used to iterate over the raw logs and unpacked data for InitialPriceUpdated events raised by the PositionManager contract.
type PositionManagerInitialPriceUpdatedIterator struct {
	Event *PositionManagerInitialPriceUpdated // Event containing the contract specifics and raw log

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
func (it *PositionManagerInitialPriceUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerInitialPriceUpdated)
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
		it.Event = new(PositionManagerInitialPriceUpdated)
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
func (it *PositionManagerInitialPriceUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerInitialPriceUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerInitialPriceUpdated represents a InitialPriceUpdated event raised by the PositionManager contract.
type PositionManagerInitialPriceUpdated struct {
	InitialPrice common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterInitialPriceUpdated is a free log retrieval operation binding the contract event 0xbfad4f58ed4ffa32358e2ae423bf8a56d8adf778ad13eb9160c0fecd99ec1577.
//
// Solidity: event InitialPriceUpdated(address _initialPrice)
func (_PositionManager *PositionManagerFilterer) FilterInitialPriceUpdated(opts *bind.FilterOpts) (*PositionManagerInitialPriceUpdatedIterator, error) {

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "InitialPriceUpdated")
	if err != nil {
		return nil, err
	}
	return &PositionManagerInitialPriceUpdatedIterator{contract: _PositionManager.contract, event: "InitialPriceUpdated", logs: logs, sub: sub}, nil
}

// WatchInitialPriceUpdated is a free log subscription operation binding the contract event 0xbfad4f58ed4ffa32358e2ae423bf8a56d8adf778ad13eb9160c0fecd99ec1577.
//
// Solidity: event InitialPriceUpdated(address _initialPrice)
func (_PositionManager *PositionManagerFilterer) WatchInitialPriceUpdated(opts *bind.WatchOpts, sink chan<- *PositionManagerInitialPriceUpdated) (event.Subscription, error) {

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "InitialPriceUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerInitialPriceUpdated)
				if err := _PositionManager.contract.UnpackLog(event, "InitialPriceUpdated", log); err != nil {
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

// ParseInitialPriceUpdated is a log parse operation binding the contract event 0xbfad4f58ed4ffa32358e2ae423bf8a56d8adf778ad13eb9160c0fecd99ec1577.
//
// Solidity: event InitialPriceUpdated(address _initialPrice)
func (_PositionManager *PositionManagerFilterer) ParseInitialPriceUpdated(log types.Log) (*PositionManagerInitialPriceUpdated, error) {
	event := new(PositionManagerInitialPriceUpdated)
	if err := _PositionManager.contract.UnpackLog(event, "InitialPriceUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerOwnershipHandoverCanceledIterator is returned from FilterOwnershipHandoverCanceled and is used to iterate over the raw logs and unpacked data for OwnershipHandoverCanceled events raised by the PositionManager contract.
type PositionManagerOwnershipHandoverCanceledIterator struct {
	Event *PositionManagerOwnershipHandoverCanceled // Event containing the contract specifics and raw log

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
func (it *PositionManagerOwnershipHandoverCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerOwnershipHandoverCanceled)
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
		it.Event = new(PositionManagerOwnershipHandoverCanceled)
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
func (it *PositionManagerOwnershipHandoverCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerOwnershipHandoverCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerOwnershipHandoverCanceled represents a OwnershipHandoverCanceled event raised by the PositionManager contract.
type PositionManagerOwnershipHandoverCanceled struct {
	PendingOwner common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOwnershipHandoverCanceled is a free log retrieval operation binding the contract event 0xfa7b8eab7da67f412cc9575ed43464468f9bfbae89d1675917346ca6d8fe3c92.
//
// Solidity: event OwnershipHandoverCanceled(address indexed pendingOwner)
func (_PositionManager *PositionManagerFilterer) FilterOwnershipHandoverCanceled(opts *bind.FilterOpts, pendingOwner []common.Address) (*PositionManagerOwnershipHandoverCanceledIterator, error) {

	var pendingOwnerRule []interface{}
	for _, pendingOwnerItem := range pendingOwner {
		pendingOwnerRule = append(pendingOwnerRule, pendingOwnerItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "OwnershipHandoverCanceled", pendingOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerOwnershipHandoverCanceledIterator{contract: _PositionManager.contract, event: "OwnershipHandoverCanceled", logs: logs, sub: sub}, nil
}

// WatchOwnershipHandoverCanceled is a free log subscription operation binding the contract event 0xfa7b8eab7da67f412cc9575ed43464468f9bfbae89d1675917346ca6d8fe3c92.
//
// Solidity: event OwnershipHandoverCanceled(address indexed pendingOwner)
func (_PositionManager *PositionManagerFilterer) WatchOwnershipHandoverCanceled(opts *bind.WatchOpts, sink chan<- *PositionManagerOwnershipHandoverCanceled, pendingOwner []common.Address) (event.Subscription, error) {

	var pendingOwnerRule []interface{}
	for _, pendingOwnerItem := range pendingOwner {
		pendingOwnerRule = append(pendingOwnerRule, pendingOwnerItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "OwnershipHandoverCanceled", pendingOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerOwnershipHandoverCanceled)
				if err := _PositionManager.contract.UnpackLog(event, "OwnershipHandoverCanceled", log); err != nil {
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

// ParseOwnershipHandoverCanceled is a log parse operation binding the contract event 0xfa7b8eab7da67f412cc9575ed43464468f9bfbae89d1675917346ca6d8fe3c92.
//
// Solidity: event OwnershipHandoverCanceled(address indexed pendingOwner)
func (_PositionManager *PositionManagerFilterer) ParseOwnershipHandoverCanceled(log types.Log) (*PositionManagerOwnershipHandoverCanceled, error) {
	event := new(PositionManagerOwnershipHandoverCanceled)
	if err := _PositionManager.contract.UnpackLog(event, "OwnershipHandoverCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerOwnershipHandoverRequestedIterator is returned from FilterOwnershipHandoverRequested and is used to iterate over the raw logs and unpacked data for OwnershipHandoverRequested events raised by the PositionManager contract.
type PositionManagerOwnershipHandoverRequestedIterator struct {
	Event *PositionManagerOwnershipHandoverRequested // Event containing the contract specifics and raw log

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
func (it *PositionManagerOwnershipHandoverRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerOwnershipHandoverRequested)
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
		it.Event = new(PositionManagerOwnershipHandoverRequested)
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
func (it *PositionManagerOwnershipHandoverRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerOwnershipHandoverRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerOwnershipHandoverRequested represents a OwnershipHandoverRequested event raised by the PositionManager contract.
type PositionManagerOwnershipHandoverRequested struct {
	PendingOwner common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOwnershipHandoverRequested is a free log retrieval operation binding the contract event 0xdbf36a107da19e49527a7176a1babf963b4b0ff8cde35ee35d6cd8f1f9ac7e1d.
//
// Solidity: event OwnershipHandoverRequested(address indexed pendingOwner)
func (_PositionManager *PositionManagerFilterer) FilterOwnershipHandoverRequested(opts *bind.FilterOpts, pendingOwner []common.Address) (*PositionManagerOwnershipHandoverRequestedIterator, error) {

	var pendingOwnerRule []interface{}
	for _, pendingOwnerItem := range pendingOwner {
		pendingOwnerRule = append(pendingOwnerRule, pendingOwnerItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "OwnershipHandoverRequested", pendingOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerOwnershipHandoverRequestedIterator{contract: _PositionManager.contract, event: "OwnershipHandoverRequested", logs: logs, sub: sub}, nil
}

// WatchOwnershipHandoverRequested is a free log subscription operation binding the contract event 0xdbf36a107da19e49527a7176a1babf963b4b0ff8cde35ee35d6cd8f1f9ac7e1d.
//
// Solidity: event OwnershipHandoverRequested(address indexed pendingOwner)
func (_PositionManager *PositionManagerFilterer) WatchOwnershipHandoverRequested(opts *bind.WatchOpts, sink chan<- *PositionManagerOwnershipHandoverRequested, pendingOwner []common.Address) (event.Subscription, error) {

	var pendingOwnerRule []interface{}
	for _, pendingOwnerItem := range pendingOwner {
		pendingOwnerRule = append(pendingOwnerRule, pendingOwnerItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "OwnershipHandoverRequested", pendingOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerOwnershipHandoverRequested)
				if err := _PositionManager.contract.UnpackLog(event, "OwnershipHandoverRequested", log); err != nil {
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

// ParseOwnershipHandoverRequested is a log parse operation binding the contract event 0xdbf36a107da19e49527a7176a1babf963b4b0ff8cde35ee35d6cd8f1f9ac7e1d.
//
// Solidity: event OwnershipHandoverRequested(address indexed pendingOwner)
func (_PositionManager *PositionManagerFilterer) ParseOwnershipHandoverRequested(log types.Log) (*PositionManagerOwnershipHandoverRequested, error) {
	event := new(PositionManagerOwnershipHandoverRequested)
	if err := _PositionManager.contract.UnpackLog(event, "OwnershipHandoverRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the PositionManager contract.
type PositionManagerOwnershipTransferredIterator struct {
	Event *PositionManagerOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *PositionManagerOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerOwnershipTransferred)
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
		it.Event = new(PositionManagerOwnershipTransferred)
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
func (it *PositionManagerOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerOwnershipTransferred represents a OwnershipTransferred event raised by the PositionManager contract.
type PositionManagerOwnershipTransferred struct {
	OldOwner common.Address
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed oldOwner, address indexed newOwner)
func (_PositionManager *PositionManagerFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, oldOwner []common.Address, newOwner []common.Address) (*PositionManagerOwnershipTransferredIterator, error) {

	var oldOwnerRule []interface{}
	for _, oldOwnerItem := range oldOwner {
		oldOwnerRule = append(oldOwnerRule, oldOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "OwnershipTransferred", oldOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerOwnershipTransferredIterator{contract: _PositionManager.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed oldOwner, address indexed newOwner)
func (_PositionManager *PositionManagerFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *PositionManagerOwnershipTransferred, oldOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var oldOwnerRule []interface{}
	for _, oldOwnerItem := range oldOwner {
		oldOwnerRule = append(oldOwnerRule, oldOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "OwnershipTransferred", oldOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerOwnershipTransferred)
				if err := _PositionManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
// Solidity: event OwnershipTransferred(address indexed oldOwner, address indexed newOwner)
func (_PositionManager *PositionManagerFilterer) ParseOwnershipTransferred(log types.Log) (*PositionManagerOwnershipTransferred, error) {
	event := new(PositionManagerOwnershipTransferred)
	if err := _PositionManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the PositionManager contract.
type PositionManagerPoolCreatedIterator struct {
	Event *PositionManagerPoolCreated // Event containing the contract specifics and raw log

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
func (it *PositionManagerPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerPoolCreated)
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
		it.Event = new(PositionManagerPoolCreated)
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
func (it *PositionManagerPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerPoolCreated represents a PoolCreated event raised by the PositionManager contract.
type PositionManagerPoolCreated struct {
	PoolId           [32]byte
	Memecoin         common.Address
	MemecoinTreasury common.Address
	TokenId          *big.Int
	CurrencyFlipped  bool
	FlaunchFee       *big.Int
	Params           PositionManagerFlaunchParams
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0xe9a023154a0e1bd430ba68aafea07b09c78a0e5406c3696fb3c0dd631fa53b64.
//
// Solidity: event PoolCreated(bytes32 indexed _poolId, address _memecoin, address _memecoinTreasury, uint256 _tokenId, bool _currencyFlipped, uint256 _flaunchFee, (string,string,string,uint256,uint256,address,uint24,uint256,bytes,bytes) _params)
func (_PositionManager *PositionManagerFilterer) FilterPoolCreated(opts *bind.FilterOpts, _poolId [][32]byte) (*PositionManagerPoolCreatedIterator, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "PoolCreated", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerPoolCreatedIterator{contract: _PositionManager.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0xe9a023154a0e1bd430ba68aafea07b09c78a0e5406c3696fb3c0dd631fa53b64.
//
// Solidity: event PoolCreated(bytes32 indexed _poolId, address _memecoin, address _memecoinTreasury, uint256 _tokenId, bool _currencyFlipped, uint256 _flaunchFee, (string,string,string,uint256,uint256,address,uint24,uint256,bytes,bytes) _params)
func (_PositionManager *PositionManagerFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *PositionManagerPoolCreated, _poolId [][32]byte) (event.Subscription, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "PoolCreated", _poolIdRule)
	if err != nil {
		log.Printf("Error on WatchPoolCreated function: %v", err)
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerPoolCreated)
				if err := _PositionManager.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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
				log.Printf("Error on WatchPoolCreated function: %v", err)
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePoolCreated is a log parse operation binding the contract event 0xe9a023154a0e1bd430ba68aafea07b09c78a0e5406c3696fb3c0dd631fa53b64.
//
// Solidity: event PoolCreated(bytes32 indexed _poolId, address _memecoin, address _memecoinTreasury, uint256 _tokenId, bool _currencyFlipped, uint256 _flaunchFee, (string,string,string,uint256,uint256,address,uint24,uint256,bytes,bytes) _params)
func (_PositionManager *PositionManagerFilterer) ParsePoolCreated(log types.Log) (*PositionManagerPoolCreated, error) {
	event := new(PositionManagerPoolCreated)
	if err := _PositionManager.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerPoolFeeDistributionUpdatedIterator is returned from FilterPoolFeeDistributionUpdated and is used to iterate over the raw logs and unpacked data for PoolFeeDistributionUpdated events raised by the PositionManager contract.
type PositionManagerPoolFeeDistributionUpdatedIterator struct {
	Event *PositionManagerPoolFeeDistributionUpdated // Event containing the contract specifics and raw log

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
func (it *PositionManagerPoolFeeDistributionUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerPoolFeeDistributionUpdated)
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
		it.Event = new(PositionManagerPoolFeeDistributionUpdated)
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
func (it *PositionManagerPoolFeeDistributionUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerPoolFeeDistributionUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerPoolFeeDistributionUpdated represents a PoolFeeDistributionUpdated event raised by the PositionManager contract.
type PositionManagerPoolFeeDistributionUpdated struct {
	PoolId          [32]byte
	FeeDistribution FeeDistributorFeeDistribution
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterPoolFeeDistributionUpdated is a free log retrieval operation binding the contract event 0xe1b2af81a774e1ebee3ca7c94c1e1a0df1210b236149a2079b8bba8dbc475a28.
//
// Solidity: event PoolFeeDistributionUpdated(bytes32 indexed _poolId, (uint24,uint24,uint24,bool) _feeDistribution)
func (_PositionManager *PositionManagerFilterer) FilterPoolFeeDistributionUpdated(opts *bind.FilterOpts, _poolId [][32]byte) (*PositionManagerPoolFeeDistributionUpdatedIterator, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "PoolFeeDistributionUpdated", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerPoolFeeDistributionUpdatedIterator{contract: _PositionManager.contract, event: "PoolFeeDistributionUpdated", logs: logs, sub: sub}, nil
}

// WatchPoolFeeDistributionUpdated is a free log subscription operation binding the contract event 0xe1b2af81a774e1ebee3ca7c94c1e1a0df1210b236149a2079b8bba8dbc475a28.
//
// Solidity: event PoolFeeDistributionUpdated(bytes32 indexed _poolId, (uint24,uint24,uint24,bool) _feeDistribution)
func (_PositionManager *PositionManagerFilterer) WatchPoolFeeDistributionUpdated(opts *bind.WatchOpts, sink chan<- *PositionManagerPoolFeeDistributionUpdated, _poolId [][32]byte) (event.Subscription, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "PoolFeeDistributionUpdated", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerPoolFeeDistributionUpdated)
				if err := _PositionManager.contract.UnpackLog(event, "PoolFeeDistributionUpdated", log); err != nil {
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

// ParsePoolFeeDistributionUpdated is a log parse operation binding the contract event 0xe1b2af81a774e1ebee3ca7c94c1e1a0df1210b236149a2079b8bba8dbc475a28.
//
// Solidity: event PoolFeeDistributionUpdated(bytes32 indexed _poolId, (uint24,uint24,uint24,bool) _feeDistribution)
func (_PositionManager *PositionManagerFilterer) ParsePoolFeeDistributionUpdated(log types.Log) (*PositionManagerPoolFeeDistributionUpdated, error) {
	event := new(PositionManagerPoolFeeDistributionUpdated)
	if err := _PositionManager.contract.UnpackLog(event, "PoolFeeDistributionUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerPoolFeesDistributedIterator is returned from FilterPoolFeesDistributed and is used to iterate over the raw logs and unpacked data for PoolFeesDistributed events raised by the PositionManager contract.
type PositionManagerPoolFeesDistributedIterator struct {
	Event *PositionManagerPoolFeesDistributed // Event containing the contract specifics and raw log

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
func (it *PositionManagerPoolFeesDistributedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerPoolFeesDistributed)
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
		it.Event = new(PositionManagerPoolFeesDistributed)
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
func (it *PositionManagerPoolFeesDistributedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerPoolFeesDistributedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerPoolFeesDistributed represents a PoolFeesDistributed event raised by the PositionManager contract.
type PositionManagerPoolFeesDistributed struct {
	PoolId           [32]byte
	DonateAmount     *big.Int
	CreatorAmount    *big.Int
	BidWallAmount    *big.Int
	GovernanceAmount *big.Int
	ProtocolAmount   *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterPoolFeesDistributed is a free log retrieval operation binding the contract event 0xc7241a69d3660bdfe5f36bdcca3b2da1fe8844366e46adb58be95171ab0665ad.
//
// Solidity: event PoolFeesDistributed(bytes32 indexed _poolId, uint256 _donateAmount, uint256 _creatorAmount, uint256 _bidWallAmount, uint256 _governanceAmount, uint256 _protocolAmount)
func (_PositionManager *PositionManagerFilterer) FilterPoolFeesDistributed(opts *bind.FilterOpts, _poolId [][32]byte) (*PositionManagerPoolFeesDistributedIterator, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "PoolFeesDistributed", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerPoolFeesDistributedIterator{contract: _PositionManager.contract, event: "PoolFeesDistributed", logs: logs, sub: sub}, nil
}

// WatchPoolFeesDistributed is a free log subscription operation binding the contract event 0xc7241a69d3660bdfe5f36bdcca3b2da1fe8844366e46adb58be95171ab0665ad.
//
// Solidity: event PoolFeesDistributed(bytes32 indexed _poolId, uint256 _donateAmount, uint256 _creatorAmount, uint256 _bidWallAmount, uint256 _governanceAmount, uint256 _protocolAmount)
func (_PositionManager *PositionManagerFilterer) WatchPoolFeesDistributed(opts *bind.WatchOpts, sink chan<- *PositionManagerPoolFeesDistributed, _poolId [][32]byte) (event.Subscription, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "PoolFeesDistributed", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerPoolFeesDistributed)
				if err := _PositionManager.contract.UnpackLog(event, "PoolFeesDistributed", log); err != nil {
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

// ParsePoolFeesDistributed is a log parse operation binding the contract event 0xc7241a69d3660bdfe5f36bdcca3b2da1fe8844366e46adb58be95171ab0665ad.
//
// Solidity: event PoolFeesDistributed(bytes32 indexed _poolId, uint256 _donateAmount, uint256 _creatorAmount, uint256 _bidWallAmount, uint256 _governanceAmount, uint256 _protocolAmount)
func (_PositionManager *PositionManagerFilterer) ParsePoolFeesDistributed(log types.Log) (*PositionManagerPoolFeesDistributed, error) {
	event := new(PositionManagerPoolFeesDistributed)
	if err := _PositionManager.contract.UnpackLog(event, "PoolFeesDistributed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerPoolFeesReceivedIterator is returned from FilterPoolFeesReceived and is used to iterate over the raw logs and unpacked data for PoolFeesReceived events raised by the PositionManager contract.
type PositionManagerPoolFeesReceivedIterator struct {
	Event *PositionManagerPoolFeesReceived // Event containing the contract specifics and raw log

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
func (it *PositionManagerPoolFeesReceivedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerPoolFeesReceived)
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
		it.Event = new(PositionManagerPoolFeesReceived)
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
func (it *PositionManagerPoolFeesReceivedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerPoolFeesReceivedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerPoolFeesReceived represents a PoolFeesReceived event raised by the PositionManager contract.
type PositionManagerPoolFeesReceived struct {
	PoolId  [32]byte
	Amount0 *big.Int
	Amount1 *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPoolFeesReceived is a free log retrieval operation binding the contract event 0xa245a9a38e8877add82f0a82c13e062ab3df16a26121977ddcca8827d46c690a.
//
// Solidity: event PoolFeesReceived(bytes32 indexed _poolId, uint256 _amount0, uint256 _amount1)
func (_PositionManager *PositionManagerFilterer) FilterPoolFeesReceived(opts *bind.FilterOpts, _poolId [][32]byte) (*PositionManagerPoolFeesReceivedIterator, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "PoolFeesReceived", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerPoolFeesReceivedIterator{contract: _PositionManager.contract, event: "PoolFeesReceived", logs: logs, sub: sub}, nil
}

// WatchPoolFeesReceived is a free log subscription operation binding the contract event 0xa245a9a38e8877add82f0a82c13e062ab3df16a26121977ddcca8827d46c690a.
//
// Solidity: event PoolFeesReceived(bytes32 indexed _poolId, uint256 _amount0, uint256 _amount1)
func (_PositionManager *PositionManagerFilterer) WatchPoolFeesReceived(opts *bind.WatchOpts, sink chan<- *PositionManagerPoolFeesReceived, _poolId [][32]byte) (event.Subscription, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "PoolFeesReceived", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerPoolFeesReceived)
				if err := _PositionManager.contract.UnpackLog(event, "PoolFeesReceived", log); err != nil {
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

// ParsePoolFeesReceived is a log parse operation binding the contract event 0xa245a9a38e8877add82f0a82c13e062ab3df16a26121977ddcca8827d46c690a.
//
// Solidity: event PoolFeesReceived(bytes32 indexed _poolId, uint256 _amount0, uint256 _amount1)
func (_PositionManager *PositionManagerFilterer) ParsePoolFeesReceived(log types.Log) (*PositionManagerPoolFeesReceived, error) {
	event := new(PositionManagerPoolFeesReceived)
	if err := _PositionManager.contract.UnpackLog(event, "PoolFeesReceived", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerPoolFeesSwappedIterator is returned from FilterPoolFeesSwapped and is used to iterate over the raw logs and unpacked data for PoolFeesSwapped events raised by the PositionManager contract.
type PositionManagerPoolFeesSwappedIterator struct {
	Event *PositionManagerPoolFeesSwapped // Event containing the contract specifics and raw log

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
func (it *PositionManagerPoolFeesSwappedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerPoolFeesSwapped)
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
		it.Event = new(PositionManagerPoolFeesSwapped)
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
func (it *PositionManagerPoolFeesSwappedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerPoolFeesSwappedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerPoolFeesSwapped represents a PoolFeesSwapped event raised by the PositionManager contract.
type PositionManagerPoolFeesSwapped struct {
	PoolId     [32]byte
	ZeroForOne bool
	Amount0    *big.Int
	Amount1    *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterPoolFeesSwapped is a free log retrieval operation binding the contract event 0xce97caf4fd0295de9544b52b4b9e79fe34c370bebb6fb71bc5baae9a70207968.
//
// Solidity: event PoolFeesSwapped(bytes32 indexed _poolId, bool zeroForOne, uint256 _amount0, uint256 _amount1)
func (_PositionManager *PositionManagerFilterer) FilterPoolFeesSwapped(opts *bind.FilterOpts, _poolId [][32]byte) (*PositionManagerPoolFeesSwappedIterator, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "PoolFeesSwapped", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerPoolFeesSwappedIterator{contract: _PositionManager.contract, event: "PoolFeesSwapped", logs: logs, sub: sub}, nil
}

// WatchPoolFeesSwapped is a free log subscription operation binding the contract event 0xce97caf4fd0295de9544b52b4b9e79fe34c370bebb6fb71bc5baae9a70207968.
//
// Solidity: event PoolFeesSwapped(bytes32 indexed _poolId, bool zeroForOne, uint256 _amount0, uint256 _amount1)
func (_PositionManager *PositionManagerFilterer) WatchPoolFeesSwapped(opts *bind.WatchOpts, sink chan<- *PositionManagerPoolFeesSwapped, _poolId [][32]byte) (event.Subscription, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "PoolFeesSwapped", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerPoolFeesSwapped)
				if err := _PositionManager.contract.UnpackLog(event, "PoolFeesSwapped", log); err != nil {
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

// ParsePoolFeesSwapped is a log parse operation binding the contract event 0xce97caf4fd0295de9544b52b4b9e79fe34c370bebb6fb71bc5baae9a70207968.
//
// Solidity: event PoolFeesSwapped(bytes32 indexed _poolId, bool zeroForOne, uint256 _amount0, uint256 _amount1)
func (_PositionManager *PositionManagerFilterer) ParsePoolFeesSwapped(log types.Log) (*PositionManagerPoolFeesSwapped, error) {
	event := new(PositionManagerPoolFeesSwapped)
	if err := _PositionManager.contract.UnpackLog(event, "PoolFeesSwapped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerPoolPremineIterator is returned from FilterPoolPremine and is used to iterate over the raw logs and unpacked data for PoolPremine events raised by the PositionManager contract.
type PositionManagerPoolPremineIterator struct {
	Event *PositionManagerPoolPremine // Event containing the contract specifics and raw log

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
func (it *PositionManagerPoolPremineIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerPoolPremine)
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
		it.Event = new(PositionManagerPoolPremine)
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
func (it *PositionManagerPoolPremineIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerPoolPremineIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerPoolPremine represents a PoolPremine event raised by the PositionManager contract.
type PositionManagerPoolPremine struct {
	PoolId        [32]byte
	PremineAmount *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterPoolPremine is a free log retrieval operation binding the contract event 0xdfa452364a13ecc87d8b629926a27f0b82206c68e4126e138157c5d853c71d84.
//
// Solidity: event PoolPremine(bytes32 indexed _poolId, int256 _premineAmount)
func (_PositionManager *PositionManagerFilterer) FilterPoolPremine(opts *bind.FilterOpts, _poolId [][32]byte) (*PositionManagerPoolPremineIterator, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "PoolPremine", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerPoolPremineIterator{contract: _PositionManager.contract, event: "PoolPremine", logs: logs, sub: sub}, nil
}

// WatchPoolPremine is a free log subscription operation binding the contract event 0xdfa452364a13ecc87d8b629926a27f0b82206c68e4126e138157c5d853c71d84.
//
// Solidity: event PoolPremine(bytes32 indexed _poolId, int256 _premineAmount)
func (_PositionManager *PositionManagerFilterer) WatchPoolPremine(opts *bind.WatchOpts, sink chan<- *PositionManagerPoolPremine, _poolId [][32]byte) (event.Subscription, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "PoolPremine", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerPoolPremine)
				if err := _PositionManager.contract.UnpackLog(event, "PoolPremine", log); err != nil {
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

// ParsePoolPremine is a log parse operation binding the contract event 0xdfa452364a13ecc87d8b629926a27f0b82206c68e4126e138157c5d853c71d84.
//
// Solidity: event PoolPremine(bytes32 indexed _poolId, int256 _premineAmount)
func (_PositionManager *PositionManagerFilterer) ParsePoolPremine(log types.Log) (*PositionManagerPoolPremine, error) {
	event := new(PositionManagerPoolPremine)
	if err := _PositionManager.contract.UnpackLog(event, "PoolPremine", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerPoolScheduledIterator is returned from FilterPoolScheduled and is used to iterate over the raw logs and unpacked data for PoolScheduled events raised by the PositionManager contract.
type PositionManagerPoolScheduledIterator struct {
	Event *PositionManagerPoolScheduled // Event containing the contract specifics and raw log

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
func (it *PositionManagerPoolScheduledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerPoolScheduled)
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
		it.Event = new(PositionManagerPoolScheduled)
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
func (it *PositionManagerPoolScheduledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerPoolScheduledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerPoolScheduled represents a PoolScheduled event raised by the PositionManager contract.
type PositionManagerPoolScheduled struct {
	PoolId      [32]byte
	FlaunchesAt *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterPoolScheduled is a free log retrieval operation binding the contract event 0x0a5b59cacc8ab09e32bf89cb0477200adacf9c0237786bf21d17f44cec998107.
//
// Solidity: event PoolScheduled(bytes32 indexed _poolId, uint256 _flaunchesAt)
func (_PositionManager *PositionManagerFilterer) FilterPoolScheduled(opts *bind.FilterOpts, _poolId [][32]byte) (*PositionManagerPoolScheduledIterator, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "PoolScheduled", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerPoolScheduledIterator{contract: _PositionManager.contract, event: "PoolScheduled", logs: logs, sub: sub}, nil
}

// WatchPoolScheduled is a free log subscription operation binding the contract event 0x0a5b59cacc8ab09e32bf89cb0477200adacf9c0237786bf21d17f44cec998107.
//
// Solidity: event PoolScheduled(bytes32 indexed _poolId, uint256 _flaunchesAt)
func (_PositionManager *PositionManagerFilterer) WatchPoolScheduled(opts *bind.WatchOpts, sink chan<- *PositionManagerPoolScheduled, _poolId [][32]byte) (event.Subscription, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "PoolScheduled", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerPoolScheduled)
				if err := _PositionManager.contract.UnpackLog(event, "PoolScheduled", log); err != nil {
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

// ParsePoolScheduled is a log parse operation binding the contract event 0x0a5b59cacc8ab09e32bf89cb0477200adacf9c0237786bf21d17f44cec998107.
//
// Solidity: event PoolScheduled(bytes32 indexed _poolId, uint256 _flaunchesAt)
func (_PositionManager *PositionManagerFilterer) ParsePoolScheduled(log types.Log) (*PositionManagerPoolScheduled, error) {
	event := new(PositionManagerPoolScheduled)
	if err := _PositionManager.contract.UnpackLog(event, "PoolScheduled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerPoolStateUpdatedIterator is returned from FilterPoolStateUpdated and is used to iterate over the raw logs and unpacked data for PoolStateUpdated events raised by the PositionManager contract.
type PositionManagerPoolStateUpdatedIterator struct {
	Event *PositionManagerPoolStateUpdated // Event containing the contract specifics and raw log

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
func (it *PositionManagerPoolStateUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerPoolStateUpdated)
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
		it.Event = new(PositionManagerPoolStateUpdated)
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
func (it *PositionManagerPoolStateUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerPoolStateUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerPoolStateUpdated represents a PoolStateUpdated event raised by the PositionManager contract.
type PositionManagerPoolStateUpdated struct {
	PoolId       [32]byte
	SqrtPriceX96 *big.Int
	Tick         *big.Int
	ProtocolFee  *big.Int
	SwapFee      *big.Int
	Liquidity    *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPoolStateUpdated is a free log retrieval operation binding the contract event 0x1a111a34a945a6d821c9dc87031a478ad3107acb9b19f2ee72d3aaa72b0849c9.
//
// Solidity: event PoolStateUpdated(bytes32 indexed _poolId, uint160 _sqrtPriceX96, int24 _tick, uint24 _protocolFee, uint24 _swapFee, uint128 _liquidity)
func (_PositionManager *PositionManagerFilterer) FilterPoolStateUpdated(opts *bind.FilterOpts, _poolId [][32]byte) (*PositionManagerPoolStateUpdatedIterator, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "PoolStateUpdated", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerPoolStateUpdatedIterator{contract: _PositionManager.contract, event: "PoolStateUpdated", logs: logs, sub: sub}, nil
}

// WatchPoolStateUpdated is a free log subscription operation binding the contract event 0x1a111a34a945a6d821c9dc87031a478ad3107acb9b19f2ee72d3aaa72b0849c9.
//
// Solidity: event PoolStateUpdated(bytes32 indexed _poolId, uint160 _sqrtPriceX96, int24 _tick, uint24 _protocolFee, uint24 _swapFee, uint128 _liquidity)
func (_PositionManager *PositionManagerFilterer) WatchPoolStateUpdated(opts *bind.WatchOpts, sink chan<- *PositionManagerPoolStateUpdated, _poolId [][32]byte) (event.Subscription, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "PoolStateUpdated", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerPoolStateUpdated)
				if err := _PositionManager.contract.UnpackLog(event, "PoolStateUpdated", log); err != nil {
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

// ParsePoolStateUpdated is a log parse operation binding the contract event 0x1a111a34a945a6d821c9dc87031a478ad3107acb9b19f2ee72d3aaa72b0849c9.
//
// Solidity: event PoolStateUpdated(bytes32 indexed _poolId, uint160 _sqrtPriceX96, int24 _tick, uint24 _protocolFee, uint24 _swapFee, uint128 _liquidity)
func (_PositionManager *PositionManagerFilterer) ParsePoolStateUpdated(log types.Log) (*PositionManagerPoolStateUpdated, error) {
	event := new(PositionManagerPoolStateUpdated)
	if err := _PositionManager.contract.UnpackLog(event, "PoolStateUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerPoolSwapIterator is returned from FilterPoolSwap and is used to iterate over the raw logs and unpacked data for PoolSwap events raised by the PositionManager contract.
type PositionManagerPoolSwapIterator struct {
	Event *PositionManagerPoolSwap // Event containing the contract specifics and raw log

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
func (it *PositionManagerPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerPoolSwap)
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
		it.Event = new(PositionManagerPoolSwap)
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
func (it *PositionManagerPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerPoolSwap represents a PoolSwap event raised by the PositionManager contract.
type PositionManagerPoolSwap struct {
	PoolId     [32]byte
	FlAmount0  *big.Int
	FlAmount1  *big.Int
	FlFee0     *big.Int
	FlFee1     *big.Int
	IspAmount0 *big.Int
	IspAmount1 *big.Int
	IspFee0    *big.Int
	IspFee1    *big.Int
	UniAmount0 *big.Int
	UniAmount1 *big.Int
	UniFee0    *big.Int
	UniFee1    *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterPoolSwap is a free log retrieval operation binding the contract event 0x35001030bac7516ed5b1daf42bbfd3eaf587acc70c90f7f00ee42d5a34d75233.
//
// Solidity: event PoolSwap(bytes32 indexed poolId, int256 flAmount0, int256 flAmount1, int256 flFee0, int256 flFee1, int256 ispAmount0, int256 ispAmount1, int256 ispFee0, int256 ispFee1, int256 uniAmount0, int256 uniAmount1, int256 uniFee0, int256 uniFee1)
func (_PositionManager *PositionManagerFilterer) FilterPoolSwap(opts *bind.FilterOpts, poolId [][32]byte) (*PositionManagerPoolSwapIterator, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "PoolSwap", poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerPoolSwapIterator{contract: _PositionManager.contract, event: "PoolSwap", logs: logs, sub: sub}, nil
}

// WatchPoolSwap is a free log subscription operation binding the contract event 0x35001030bac7516ed5b1daf42bbfd3eaf587acc70c90f7f00ee42d5a34d75233.
//
// Solidity: event PoolSwap(bytes32 indexed poolId, int256 flAmount0, int256 flAmount1, int256 flFee0, int256 flFee1, int256 ispAmount0, int256 ispAmount1, int256 ispFee0, int256 ispFee1, int256 uniAmount0, int256 uniAmount1, int256 uniFee0, int256 uniFee1)
func (_PositionManager *PositionManagerFilterer) WatchPoolSwap(opts *bind.WatchOpts, sink chan<- *PositionManagerPoolSwap, poolId [][32]byte) (event.Subscription, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "PoolSwap", poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerPoolSwap)
				if err := _PositionManager.contract.UnpackLog(event, "PoolSwap", log); err != nil {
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

// ParsePoolSwap is a log parse operation binding the contract event 0x35001030bac7516ed5b1daf42bbfd3eaf587acc70c90f7f00ee42d5a34d75233.
//
// Solidity: event PoolSwap(bytes32 indexed poolId, int256 flAmount0, int256 flAmount1, int256 flFee0, int256 flFee1, int256 ispAmount0, int256 ispAmount1, int256 ispFee0, int256 ispFee1, int256 uniAmount0, int256 uniAmount1, int256 uniFee0, int256 uniFee1)
func (_PositionManager *PositionManagerFilterer) ParsePoolSwap(log types.Log) (*PositionManagerPoolSwap, error) {
	event := new(PositionManagerPoolSwap)
	if err := _PositionManager.contract.UnpackLog(event, "PoolSwap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerReferralEscrowUpdatedIterator is returned from FilterReferralEscrowUpdated and is used to iterate over the raw logs and unpacked data for ReferralEscrowUpdated events raised by the PositionManager contract.
type PositionManagerReferralEscrowUpdatedIterator struct {
	Event *PositionManagerReferralEscrowUpdated // Event containing the contract specifics and raw log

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
func (it *PositionManagerReferralEscrowUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerReferralEscrowUpdated)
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
		it.Event = new(PositionManagerReferralEscrowUpdated)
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
func (it *PositionManagerReferralEscrowUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerReferralEscrowUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerReferralEscrowUpdated represents a ReferralEscrowUpdated event raised by the PositionManager contract.
type PositionManagerReferralEscrowUpdated struct {
	ReferralEscrow common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterReferralEscrowUpdated is a free log retrieval operation binding the contract event 0x9c922de256a07b4d188faacda5c1abb2cae12f74f4370d5c2f11efb37a742d70.
//
// Solidity: event ReferralEscrowUpdated(address _referralEscrow)
func (_PositionManager *PositionManagerFilterer) FilterReferralEscrowUpdated(opts *bind.FilterOpts) (*PositionManagerReferralEscrowUpdatedIterator, error) {

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "ReferralEscrowUpdated")
	if err != nil {
		return nil, err
	}
	return &PositionManagerReferralEscrowUpdatedIterator{contract: _PositionManager.contract, event: "ReferralEscrowUpdated", logs: logs, sub: sub}, nil
}

// WatchReferralEscrowUpdated is a free log subscription operation binding the contract event 0x9c922de256a07b4d188faacda5c1abb2cae12f74f4370d5c2f11efb37a742d70.
//
// Solidity: event ReferralEscrowUpdated(address _referralEscrow)
func (_PositionManager *PositionManagerFilterer) WatchReferralEscrowUpdated(opts *bind.WatchOpts, sink chan<- *PositionManagerReferralEscrowUpdated) (event.Subscription, error) {

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "ReferralEscrowUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerReferralEscrowUpdated)
				if err := _PositionManager.contract.UnpackLog(event, "ReferralEscrowUpdated", log); err != nil {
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

// ParseReferralEscrowUpdated is a log parse operation binding the contract event 0x9c922de256a07b4d188faacda5c1abb2cae12f74f4370d5c2f11efb37a742d70.
//
// Solidity: event ReferralEscrowUpdated(address _referralEscrow)
func (_PositionManager *PositionManagerFilterer) ParseReferralEscrowUpdated(log types.Log) (*PositionManagerReferralEscrowUpdated, error) {
	event := new(PositionManagerReferralEscrowUpdated)
	if err := _PositionManager.contract.UnpackLog(event, "ReferralEscrowUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerReferrerFeePaidIterator is returned from FilterReferrerFeePaid and is used to iterate over the raw logs and unpacked data for ReferrerFeePaid events raised by the PositionManager contract.
type PositionManagerReferrerFeePaidIterator struct {
	Event *PositionManagerReferrerFeePaid // Event containing the contract specifics and raw log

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
func (it *PositionManagerReferrerFeePaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerReferrerFeePaid)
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
		it.Event = new(PositionManagerReferrerFeePaid)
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
func (it *PositionManagerReferrerFeePaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerReferrerFeePaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerReferrerFeePaid represents a ReferrerFeePaid event raised by the PositionManager contract.
type PositionManagerReferrerFeePaid struct {
	PoolId    [32]byte
	Recipient common.Address
	Token     common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterReferrerFeePaid is a free log retrieval operation binding the contract event 0x3ca4a7850462c23d5854e8b3e852626beb21b37354c670c0135ab46f0c4bdc31.
//
// Solidity: event ReferrerFeePaid(bytes32 indexed _poolId, address _recipient, address _token, uint256 _amount)
func (_PositionManager *PositionManagerFilterer) FilterReferrerFeePaid(opts *bind.FilterOpts, _poolId [][32]byte) (*PositionManagerReferrerFeePaidIterator, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "ReferrerFeePaid", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return &PositionManagerReferrerFeePaidIterator{contract: _PositionManager.contract, event: "ReferrerFeePaid", logs: logs, sub: sub}, nil
}

// WatchReferrerFeePaid is a free log subscription operation binding the contract event 0x3ca4a7850462c23d5854e8b3e852626beb21b37354c670c0135ab46f0c4bdc31.
//
// Solidity: event ReferrerFeePaid(bytes32 indexed _poolId, address _recipient, address _token, uint256 _amount)
func (_PositionManager *PositionManagerFilterer) WatchReferrerFeePaid(opts *bind.WatchOpts, sink chan<- *PositionManagerReferrerFeePaid, _poolId [][32]byte) (event.Subscription, error) {

	var _poolIdRule []interface{}
	for _, _poolIdItem := range _poolId {
		_poolIdRule = append(_poolIdRule, _poolIdItem)
	}

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "ReferrerFeePaid", _poolIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerReferrerFeePaid)
				if err := _PositionManager.contract.UnpackLog(event, "ReferrerFeePaid", log); err != nil {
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

// ParseReferrerFeePaid is a log parse operation binding the contract event 0x3ca4a7850462c23d5854e8b3e852626beb21b37354c670c0135ab46f0c4bdc31.
//
// Solidity: event ReferrerFeePaid(bytes32 indexed _poolId, address _recipient, address _token, uint256 _amount)
func (_PositionManager *PositionManagerFilterer) ParseReferrerFeePaid(log types.Log) (*PositionManagerReferrerFeePaid, error) {
	event := new(PositionManagerReferrerFeePaid)
	if err := _PositionManager.contract.UnpackLog(event, "ReferrerFeePaid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PositionManagerWithdrawalIterator is returned from FilterWithdrawal and is used to iterate over the raw logs and unpacked data for Withdrawal events raised by the PositionManager contract.
type PositionManagerWithdrawalIterator struct {
	Event *PositionManagerWithdrawal // Event containing the contract specifics and raw log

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
func (it *PositionManagerWithdrawalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PositionManagerWithdrawal)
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
		it.Event = new(PositionManagerWithdrawal)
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
func (it *PositionManagerWithdrawalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PositionManagerWithdrawalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PositionManagerWithdrawal represents a Withdrawal event raised by the PositionManager contract.
type PositionManagerWithdrawal struct {
	Sender    common.Address
	Recipient common.Address
	Token     common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWithdrawal is a free log retrieval operation binding the contract event 0x342e7ff505a8a0364cd0dc2ff195c315e43bce86b204846ecd36913e117b109e.
//
// Solidity: event Withdrawal(address _sender, address _recipient, address _token, uint256 _amount)
func (_PositionManager *PositionManagerFilterer) FilterWithdrawal(opts *bind.FilterOpts) (*PositionManagerWithdrawalIterator, error) {

	logs, sub, err := _PositionManager.contract.FilterLogs(opts, "Withdrawal")
	if err != nil {
		return nil, err
	}
	return &PositionManagerWithdrawalIterator{contract: _PositionManager.contract, event: "Withdrawal", logs: logs, sub: sub}, nil
}

// WatchWithdrawal is a free log subscription operation binding the contract event 0x342e7ff505a8a0364cd0dc2ff195c315e43bce86b204846ecd36913e117b109e.
//
// Solidity: event Withdrawal(address _sender, address _recipient, address _token, uint256 _amount)
func (_PositionManager *PositionManagerFilterer) WatchWithdrawal(opts *bind.WatchOpts, sink chan<- *PositionManagerWithdrawal) (event.Subscription, error) {

	logs, sub, err := _PositionManager.contract.WatchLogs(opts, "Withdrawal")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PositionManagerWithdrawal)
				if err := _PositionManager.contract.UnpackLog(event, "Withdrawal", log); err != nil {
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

// ParseWithdrawal is a log parse operation binding the contract event 0x342e7ff505a8a0364cd0dc2ff195c315e43bce86b204846ecd36913e117b109e.
//
// Solidity: event Withdrawal(address _sender, address _recipient, address _token, uint256 _amount)
func (_PositionManager *PositionManagerFilterer) ParseWithdrawal(log types.Log) (*PositionManagerWithdrawal, error) {
	event := new(PositionManagerWithdrawal)
	if err := _PositionManager.contract.UnpackLog(event, "Withdrawal", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
