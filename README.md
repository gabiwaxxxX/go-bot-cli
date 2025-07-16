# Go Bot CLI - Architecture & Functionality Guide for Rust Port

## Project Overview

This is a sophisticated DeFi trading bot CLI application that provides automated trading, token listing monitoring, and smart contract interaction capabilities across multiple blockchain networks. The bot specializes in token sniping, liquidity tracking, and automated trading strategies.

## Architecture Overview

### Core Structure

```
bot-cli/
├── cmd/                    # CLI commands and entry points
├── commonF/               # Common utilities and shared functions
├── commonData/           # Data structures and smart contract bindings
│   ├── SC/              # Smart contract Go bindings
│   └── listing/         # Token listing and blockchain data
├── snipe/               # Token sniping functionality
├── listing/             # Token listing monitoring
├── manageListing/       # Listing management utilities
├── dip_tracking/        # Price dip tracking
├── discord/             # Discord integration
└── main.go             # Application entry point
```

### Key Components

#### 1. **Command System** (`cmd/`)
- **Root Command**: [`cmd/root.go`](cmd/root.go) - Main CLI entry point
- **Add Listing**: [`cmd/addListing.go`](cmd/addListing.go) - Add new token listings
- **Dip Tracking**: [`cmd/dipTracking.go`](cmd/dipTracking.go) - Track price dips
- **Listing Management**: [`cmd/listing.go`](cmd/listing.go) - Manage token listings
- **Sniping**: [`cmd/snipe.go`](cmd/snipe.go) - Token sniping operations
- **Swapping**: [`cmd/swap.go`](cmd/swap.go) - Token swapping functionality

#### 2. **Common Functions** (`commonF/`)
- **Network**: [`commonF/network.go`](commonF/network.go) - Ethereum client management
  - [`GetClient`](commonF/network.go) - Create Ethereum client
  - [`BaseClient`](commonF/network.go) - WebSocket client connection
  - [`Reconnect`](commonF/network.go) - Auto-reconnection logic
- **User Management**: [`commonF/user.go`](commonF/user.go) - User authentication and wallet management

#### 3. **Smart Contract Bindings** (`commonData/SC/`)
- **ERC20**: [`commonData/SC/erc20/erc20.go`](commonData/SC/erc20/erc20.go) - Standard token contract
- **Uniswap V2**: 
  - Router: [`commonData/SC/UniswapV2Router/UniswapV2Router.go`](commonData/SC/UniswapV2Router/UniswapV2Router.go)
  - Factory: [`commonData/SC/UniswapV2Factory/UniswapV2Factory.go`](commonData/SC/UniswapV2Factory/UniswapV2Factory.go)
- **Uniswap V3**: 
  - Router: [`commonData/SC/UniswapV3Router/UniswapV3Router.go`](commonData/SC/UniswapV3Router/UniswapV3Router.go)
  - Factory: [`commonData/SC/UniswapV3Factory/UniswapV3Factory.go`](commonData/SC/UniswapV3Factory/UniswapV3Factory.go)
  - Pool: [`commonData/SC/UniswapV3Pool/UniswapV3Pool.go`](commonData/SC/UniswapV3Pool/UniswapV3Pool.go)
- **Balancer**: [`commonData/SC/Vault/Vault.go`](commonData/SC/Vault/Vault.go) - Balancer V2 vault operations
- **Position Manager**: [`commonData/SC/PositionManager/PositionManager.go`](commonData/SC/PositionManager/PositionManager.go)
- **Custom Contracts**: [`commonData/SC/Vyper_contract/Vyper_contract.go`](commonData/SC/Vyper_contract/Vyper_contract.go)

#### 4. **Token Sniping System** (`snipe/`)
- **Core Logic**: [`snipe/newVersion.go`](snipe/newVersion.go) - Main sniping implementation
- **Transaction Management**: [`snipe/sideF.go`](snipe/sideF.go) - Transaction handling and monitoring
- **Basic Functions**: [`snipe/basicFunctions.go`](snipe/basicFunctions.go) - Utility functions
- **Sell Operations**: [`snipe/sellRelated.go`](snipe/sellRelated.go) - Selling logic

#### 5. **Listing Management** (`listing/` & `manageListing/`)
- **Factory Functions**: [`listing/FactoryFunctions.go`](listing/FactoryFunctions.go) - DEX factory monitoring
- **Smart Contract Analysis**: [`listing/smartContract.go`](listing/smartContract.go) - Contract verification
- **Data Management**: [`manageListing/newData.go`](manageListing/newData.go) - Import/export functionality

## Core Functionalities

### 1. **Token Sniping**
- **Automated Trading**: Monitor new token listings and execute trades
- **Multi-DEX Support**: Works with Uniswap V2/V3, Balancer, and other DEXs
- **Gas Optimization**: Dynamic gas pricing and estimation
- **Transaction Monitoring**: Real-time transaction status tracking
- **Profit Calculation**: Calculate profits from trades including gas costs

**Key Functions:**
- [`CreateTxBuy`](snipe/newVersion.go) - Create buy transactions
- [`GetAmountsFromReceiptS`](snipe/sideF.go) - Extract amounts from transaction receipts
- [`AwaitToConfirmTx`](snipe/sideF.go) - Wait for transaction confirmation
- [`GetRevertReason`](snipe/sideF.go) - Get revert reasons for failed transactions

### 2. **Multi-Chain Support**
- **Ethereum Mainnet**
- **Arbitrum**
- **Optimism**
- **Base**
- **Polygon**
- **BSC**

**Network Management:**
- Dynamic RPC endpoint switching
- Chain-specific configuration
- Auto-reconnection on network failures

### 3. **DEX Integration**
- **Uniswap V2/V3**: Full swap functionality
- **Balancer**: Advanced pool operations via [`Vault.Swap`](commonData/SC/Vault/Vault.go)
- **Custom DEX Support**: Configurable factory and router addresses

### 4. **Smart Contract Analysis**
- **Contract Verification**: Check if contracts are verified on block explorers
- **Social Media Extraction**: Extract social links from contract source code
- **Function Analysis**: Parse and analyze contract functions
- **Honeypot Detection**: Identify malicious contracts

### 5. **Listing Management**
- **New Token Detection**: Monitor factory contracts for new pair creation
- **Database Integration**: MongoDB integration for data persistence
- **Chain Management**: Add/remove supported chains
- **DEX Configuration**: Manage DEX router and factory addresses

### 6. **Transaction Management**
- **Gas Estimation**: Dynamic gas price calculation
- **Transaction Signing**: Private key management and signing
- **Receipt Analysis**: Parse transaction logs and events
- **Error Handling**: Comprehensive error reporting and retry logic

### 7. **User Interface**
- **CLI Commands**: Interactive command-line interface
- **Real-time Monitoring**: Live price and transaction updates
- **Discord Integration**: Notifications and alerts
- **Configuration Management**: Environment-based configuration

## Technical Requirements for Rust Port

### 1. **Dependencies Required**
- **Web3 Library**: `ethers-rs` for Ethereum interactions
- **HTTP Client**: `reqwest` for API calls
- **JSON Handling**: `serde` for serialization
- **CLI Framework**: `clap` for command-line interface
- **Database**: `mongodb` driver for data persistence
- **Async Runtime**: `tokio` for async operations
- **Cryptography**: `secp256k1` for key management

### 2. **Smart Contract Integration**
- Generate Rust bindings for all smart contracts
- Implement ABI encoding/decoding
- Event parsing and filtering
- Transaction building and signing

### 3. **Architecture Patterns**
- **Modular Design**: Separate modules for each functionality
- **Error Handling**: Comprehensive error types and handling
- **Configuration**: Environment-based configuration management
- **Logging**: Structured logging with multiple levels
- **Testing**: Unit and integration tests for all components

### 4. **Key Data Structures**
```rust
// Equivalent to Go's SnipeStructure
struct SnipeConfiguration {
    chain_name: String,
    tokens: Vec<TokenInfo>,
    router_address: String,
    amounts: AmountInfo,
}

// Network client management
struct NetworkClient {
    client: Provider<Http>,
    chain_id: U256,
}

// Transaction handling
struct TransactionManager {
    signer: LocalWallet,
    gas_estimator: GasEstimator,
}
```

### 5. **Performance Considerations**
- **Concurrent Processing**: Use async/await for non-blocking operations
- **Memory Management**: Efficient data structures and memory usage
- **Network Optimization**: Connection pooling and retry mechanisms
- **Real-time Processing**: WebSocket connections for live data

## Key Features to Implement

### 1. **Core Trading Engine**
- Token sniping with configurable parameters
- Multi-chain transaction execution
- Gas price optimization
- Slippage protection
- MEV protection strategies

### 2. **Monitoring System**
- Real-time token listing detection
- Price movement tracking
- Transaction success/failure monitoring
- Performance metrics collection

### 3. **Risk Management**
- Position sizing algorithms
- Stop-loss mechanisms
- Maximum slippage controls
- Blacklist management

### 4. **Data Management**
- Token metadata caching
- Transaction history storage
- Performance analytics
- Configuration backup/restore

### 5. **Integration Layer**
- Block explorer API integration
- DEX API integrations
- Discord webhook notifications
- External data feeds

## Migration Strategy

1. **Phase 1**: Core infrastructure (networking, configuration, logging)
2. **Phase 2**: Smart contract bindings and basic transaction handling
3. **Phase 3**: Trading engine and sniping logic
4. **Phase 4**: Advanced features (analytics, monitoring, integrations)
5. **Phase 5**: Testing, optimization, and deployment

## Security Considerations

- **Private Key Management**: Secure storage and handling
- **Transaction Signing**: Proper key derivation and signing
- **Network Security**: SSL/TLS for all connections
- **Input Validation**: Comprehensive input sanitization
- **Rate Limiting**: Prevent API abuse and rate limiting

This architecture provides a solid foundation for building a high-performance DeFi trading bot in Rust with all the functionality of the original Go implementation.