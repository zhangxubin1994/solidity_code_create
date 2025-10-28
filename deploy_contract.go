package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"time"

	"solidity_code_create/contracts/counter"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	infuraURL1  = "https://sepolia.infura.io/v3/d21ec194c7bd497fa6d359c14fd81bd5"
	privateKey1 = "4287e14dcecb27118cfbee645471a92b3d1e07630d749ae396d6170d7089c8c7" // 部署合约的账户私钥
)

func main() {
	// 连接到 Sepolia 测试网络
	client, err := ethclient.Dial(infuraURL1)
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Close()

	fmt.Println("成功连接到 Sepolia 测试网络")

	// 部署合约
	contractAddress, err := deployCounterContract(client)
	if err != nil {
		log.Fatalf("部署合约失败: %v", err)
	}

	fmt.Printf("合约部署成功！地址: %s\n", contractAddress.Hex())
	fmt.Printf("可以在 https://sepolia.etherscan.io/address/%s 查看合约\n", contractAddress.Hex())

	// 等待区块确认
	time.Sleep(30 * time.Second)

	// 与合约交互
	//interactWithCounter(client, contractAddress)
}

// 部署计数器合约
func deployCounterContract(client *ethclient.Client) (common.Address, error) {
	// 从私钥恢复账户
	privateKeyECDSA, err := crypto.HexToECDSA(privateKey1)
	if err != nil {
		return common.Address{}, fmt.Errorf("私钥解析失败: %v", err)
	}

	publicKey := privateKeyECDSA.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return common.Address{}, fmt.Errorf("无法获取公钥")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Printf("部署账户: %s\n", fromAddress.Hex())

	// 获取 nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return common.Address{}, fmt.Errorf("获取 nonce 失败: %v", err)
	}

	// 获取 gas 价格
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return common.Address{}, fmt.Errorf("获取 gas 价格失败: %v", err)
	}

	// 获取链 ID
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		return common.Address{}, fmt.Errorf("获取链 ID 失败: %v", err)
	}

	// 创建认证对象
	auth, err := bind.NewKeyedTransactorWithChainID(privateKeyECDSA, chainID)
	if err != nil {
		return common.Address{}, fmt.Errorf("创建认证对象失败: %v", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)     // 0 wei
	auth.GasLimit = uint64(300000) // gas 限制
	auth.GasPrice = gasPrice

	// 初始计数器值
	initialCount := big.NewInt(10)

	// 部署合约
	address, tx, instance, err := counter.DeployCounter(auth, client, initialCount)
	if err != nil {
		return common.Address{}, fmt.Errorf("部署合约失败: %v", err)
	}

	fmt.Printf("合约部署交易哈希: %s\n", tx.Hash().Hex())
	fmt.Printf("合约地址: %s\n", address.Hex())
	fmt.Printf("初始计数器值: %d\n", initialCount)

	_ = instance // 避免未使用变量警告

	// 等待交易确认
	fmt.Println("等待合约部署确认...")
	time.Sleep(30 * time.Second)

	return address, nil
}
