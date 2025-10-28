// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

/**
 * @title 简单的计数器合约
 * @dev 提供增加、减少和获取计数器值的功能
 */
contract Counter {
    uint256 private count;
    address public owner;

    // 事件定义
    event CountIncreased(uint256 newCount, address indexed by);
    event CountDecreased(uint256 newCount, address indexed by);
    event CountReset(uint256 newCount, address indexed by);

    // 修饰器：只有合约所有者可以调用
    modifier onlyOwner() {
        require(msg.sender == owner, "Only owner can call this function");
        _;
    }

    /**
     * @dev 构造函数，初始化计数器
     * @param _initialCount 初始计数值
     */
    constructor(uint256 _initialCount) {
        count = _initialCount;
        owner = msg.sender;
    }

    /**
     * @dev 增加计数器值
     * @return 新的计数值
     */
    function increment() public returns (uint256) {
        count += 1;
        emit CountIncreased(count, msg.sender);
        return count;
    }

    /**
     * @dev 减少计数器值
     * @return 新的计数值
     */
    function decrement() public returns (uint256) {
        require(count > 0, "Counter cannot be negative");
        count -= 1;
        emit CountDecreased(count, msg.sender);
        return count;
    }

    /**
     * @dev 获取当前计数器值
     * @return 当前计数值
     */
    function getCount() public view returns (uint256) {
        return count;
    }

    /**
     * @dev 重置计数器（仅所有者）
     * @param _newCount 新的计数值
     */
    function resetCount(uint256 _newCount) public onlyOwner {
        count = _newCount;
        emit CountReset(count, msg.sender);
    }

    /**
     * @dev 获取合约所有者
     * @return 所有者地址
     */
    function getOwner() public view returns (address) {
        return owner;
    }
}