# Makefile for SDCS project

# 二进制输出目录
BIN_DIR := ../bin
# 二进制文件名
TARGET := sdcs
# Go 源码路径
SRC := ./

# 默认目标
all: build

# 创建 bin 目录并编译
build:
	@mkdir -p $(BIN_DIR)
	@echo "Building $(TARGET)..."
	@go build -o $(BIN_DIR)/$(TARGET) $(SRC)/main.go
	@echo "Build finished: $(BIN_DIR)/$(TARGET)"

# 清理二进制文件
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)
	@echo "Clean done."

.PHONY: all build clean install