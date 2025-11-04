# 使用 Ubuntu 20.04 作为基础镜像
FROM ubuntu:20.04

# 换源为清华源
RUN sed -i 's|archive.ubuntu.com|mirrors.tuna.tsinghua.edu.cn|g' /etc/apt/sources.list \
    && apt-get update \
    && apt-get install -y wget build-essential \
    && rm -rf /var/lib/apt/lists/*

# 安装 Go
ARG GO_VERSION=1.25.0
ARG GOARCH=arm64

RUN wget https://dl.google.com/go/go${GO_VERSION}.linux-${GOARCH}.tar.gz && \
    tar -C /usr/local -xzf go${GO_VERSION}.linux-${GOARCH}.tar.gz && \
    rm go${GO_VERSION}.linux-${GOARCH}.tar.gz

ENV PATH=$PATH:/usr/local/go/bin \
    GOPROXY=https://goproxy.cn,direct \
    GO111MODULE=on

# 设置工作目录
WORKDIR /app

# 拷贝项目代码
COPY ./src ./src
COPY ./config ./config

# 编译 Go 项目
RUN cd src && go mod tidy && go build -ldflags="-X 'sdcs/transport.ENABLE_LOG=false'" -o /usr/local/bin/sdcs main.go

# 仅暴露运行端口
EXPOSE 9527

# 不设置 ENTRYPOINT，让 docker-compose 控制启动方式
CMD ["/usr/local/bin/sdcs"]