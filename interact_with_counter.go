package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"time"

	"solidity_code_create/contracts/Counter"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	infuraURL  = "https://sepolia.infura.io/v3/d21ec194c7bd497fa6d359c14fd81bd5"
	privateKey = "e40de2f80d8ee3dd0dff3eaadbdd25eda34ec7f19bed9df694bb9903240504f5"
	// 替换为你的合约地址
	contractAddress = "0x91D865fF9578Df0E1E2C74043954c874C72109D0"
)

func main() {
	// 连接到 Sepolia 测试网络
	client, err := ethclient.Dial(infuraURL)
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Close()

	fmt.Println("成功连接到 Sepolia 测试网络")

	// 连接到已部署的合约
	addr := common.HexToAddress(contractAddress)
	interactWithCounter(client, addr)
}

func interactWithCounter(client *ethclient.Client, contractAddress common.Address) {
	// 创建合约实例
	instance, err := counter.NewCounter(contractAddress, client)
	if err != nil {
		log.Fatalf("创建合约实例失败: %v", err)
	}

	fmt.Printf("连接到合约: %s\n", contractAddress.Hex())

	// 读取合约信息
	readContractData(instance)

	// 与合约交互（写入操作）
	interactWithContract(client, instance, contractAddress)
}

// 读取合约数据（不需要 gas）
func readContractData(instance *counter.Counter) {
	fmt.Println("\n=== 读取合约数据 ===")

	// 获取当前计数器值
	count, err := instance.GetCount(nil)
	if err != nil {
		log.Fatalf("获取计数器值失败: %v", err)
	}
	fmt.Printf("当前计数器值: %d\n", count)

	// 获取合约所有者
	owner, err := instance.GetOwner(nil)
	if err != nil {
		log.Fatalf("获取所有者失败: %v", err)
	}
	fmt.Printf("合约所有者: %s\n", owner.Hex())
}

// 与合约交互（需要 gas 的写入操作）
func interactWithContract(client *ethclient.Client, instance *counter.Counter, contractAddress common.Address) {
	fmt.Println("\n=== 与合约交互 ===")

	// 从私钥恢复账户
	privateKeyECDSA, err := crypto.HexToECDSA(privateKey)
	if err != nil {
		log.Fatalf("私钥解析失败: %v", err)
	}

	publicKey := privateKeyECDSA.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("无法获取公钥")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Printf("操作账户: %s\n", fromAddress.Hex())

	// 获取链 ID
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatalf("获取链 ID 失败: %v", err)
	}

	// 创建认证对象
	auth, err := bind.NewKeyedTransactorWithChainID(privateKeyECDSA, chainID)
	if err != nil {
		log.Fatalf("创建认证对象失败: %v", err)
	}

	// 1. 增加计数器
	fmt.Println("\n1. 增加计数器...")
	auth.GasLimit = uint64(300000)
	auth.GasPrice, err = client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatalf("获取 gas 价格失败: %v", err)
	}

	tx, err := instance.Increment(auth)
	if err != nil {
		log.Fatalf("增加计数器失败: %v", err)
	}
	fmt.Printf("增加计数器交易哈希: %s\n", tx.Hash().Hex())

	// 等待交易确认
	waitForTransaction(client, tx.Hash(), "增加计数器")

	// 读取新的计数器值
	count, _ := instance.GetCount(nil)
	fmt.Printf("增加后的计数器值: %d\n", count)

	// 2. 再次增加计数器
	fmt.Println("\n2. 再次增加计数器...")
	auth.GasPrice, _ = client.SuggestGasPrice(context.Background())
	tx, err = instance.Increment(auth)
	if err != nil {
		log.Fatalf("第二次增加计数器失败: %v", err)
	}
	fmt.Printf("第二次增加计数器交易哈希: %s\n", tx.Hash().Hex())

	waitForTransaction(client, tx.Hash(), "第二次增加计数器")

	// 读取最终计数器值
	count, _ = instance.GetCount(nil)
	fmt.Printf("最终计数器值: %d\n", count)

	// 3. 尝试减少计数器（如果当前账户是所有者）
	fmt.Println("\n3. 减少计数器...")
	auth.GasPrice, _ = client.SuggestGasPrice(context.Background())
	tx, err = instance.Decrement(auth)
	if err != nil {
		fmt.Printf("减少计数器失败 (可能不是所有者或无权限): %v\n", err)
	} else {
		fmt.Printf("减少计数器交易哈希: %s\n", tx.Hash().Hex())
		waitForTransaction(client, tx.Hash(), "减少计数器")

		count, _ = instance.GetCount(nil)
		fmt.Printf("减少后的计数器值: %d\n", count)
	}

	// 4. 重置计数器（仅所有者）
	owner, _ := instance.GetOwner(nil)
	if fromAddress.Hex() == owner.Hex() {
		fmt.Println("\n4. 重置计数器（所有者操作）...")
		auth.GasPrice, _ = client.SuggestGasPrice(context.Background())
		tx, err = instance.ResetCount(auth, big.NewInt(5))
		if err != nil {
			log.Fatalf("重置计数器失败: %v", err)
		}
		fmt.Printf("重置计数器交易哈希: %s\n", tx.Hash().Hex())

		waitForTransaction(client, tx.Hash(), "重置计数器")

		count, _ = instance.GetCount(nil)
		fmt.Printf("重置后的计数器值: %d\n", count)
	} else {
		fmt.Printf("\n当前账户不是合约所有者，无法重置计数器\n")
		fmt.Printf("合约所有者: %s\n", owner.Hex())
	}
}

// 等待交易确认
func waitForTransaction(client *ethclient.Client, txHash common.Hash, operation string) {
	fmt.Printf("等待 %s 交易确认...\n", operation)

	start := time.Now()
	timeout := time.Minute * 2
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			_, isPending, err := client.TransactionByHash(context.Background(), txHash)
			if err != nil {
				fmt.Printf("查询交易状态错误: %v\n", err)
				continue
			}

			if !isPending {
				receipt, err := client.TransactionReceipt(context.Background(), txHash)
				if err != nil {
					fmt.Printf("获取交易收据错误: %v\n", err)
					return
				}

				fmt.Printf("%s 交易已确认！区块: %d, Gas 使用: %d, 状态: %s\n",
					operation, receipt.BlockNumber.Uint64(), receipt.GasUsed,
					getStatusText(receipt.Status))
				fmt.Printf("确认时间: %v\n", time.Since(start))
				return
			}
			fmt.Printf("%s 交易仍在等待确认... (已等待: %v)\n", operation, time.Since(start))

		case <-time.After(timeout):
			fmt.Printf("%s 交易确认超时 (等待了 %v)\n", operation, timeout)
			return
		}
	}
}

func getStatusText(status uint64) string {
	if status == 1 {
		return "成功"
	}
	return "失败"
}
