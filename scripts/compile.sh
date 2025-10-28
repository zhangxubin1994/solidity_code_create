#!/bin/bash

# 创建输出目录
mkdir -p build

# 编译合约，生成 ABI 和字节码
echo "编译 Counter.sol..."
#npx solc --abi --bin --overwrite -o build contracts/Counter.sol

# 生成 Go 绑定代码
echo "生成 Go 绑定代码..."
abigen --abi=build/Counter.abi --bin=build/Counter.bin --pkg=counter --out=contracts/counter/counter.go

echo "编译完成！"