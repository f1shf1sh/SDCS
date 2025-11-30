FROM ubuntu:20.04 AS builder

RUN sed -i 's|archive.ubuntu.com|mirrors.tuna.tsinghua.edu.cn|g' /etc/apt/sources.list \
    && apt-get update \
    && apt-get install -y wget build-essential \
    && rm -rf /var/lib/apt/lists/*

ARG GO_VERSION=1.25.0
ARG GOARCH=amd64

RUN wget https://dl.google.com/go/go${GO_VERSION}.linux-${GOARCH}.tar.gz && \
    tar -C /usr/local -xzf go${GO_VERSION}.linux-${GOARCH}.tar.gz && \
    rm go${GO_VERSION}.linux-${GOARCH}.tar.gz

ENV PATH=$PATH:/usr/local/go/bin \
    GOPROXY=https://goproxy.cn,direct \
    GO111MODULE=on

WORKDIR /app
COPY ./src ./src
COPY ./config ./config

RUN cd src && go mod tidy && go build -ldflags="-s -w -X 'sdcs/transport.ENABLE_LOG=false'" -o /sdcs main.go

FROM ubuntu:20.04
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /sdcs /usr/local/bin/sdcs
COPY ./config ./config

EXPOSE 9527
CMD ["/usr/local/bin/sdcs"]