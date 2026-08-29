#!/bin/bash
set -e

ZIG_TARGET=$1
GOOS=$2
GOARCH=$3
OUT=$4
VERSION=$5

echo "Compiling libpcap for $ZIG_TARGET..."
cd /opt/libpcap-1.10.4
make clean || true
export CC="zig cc -target $ZIG_TARGET"
export CXX="zig c++ -target $ZIG_TARGET"
export AR="zig ar"
export RANLIB="zig ranlib"
./configure --host=$ZIG_TARGET --with-pcap=linux --disable-dbus --disable-bluetooth --disable-usb --without-libnl
make -j$(nproc)

echo "Compiling Go app for $GOOS/$GOARCH..."
cd /app
export CGO_ENABLED=1
export GOOS=$GOOS
export GOARCH=$GOARCH
export CGO_CFLAGS="-I/opt/libpcap-1.10.4"
export CGO_LDFLAGS="-L/opt/libpcap-1.10.4 -lpcap"
export CC="zig cc -target $ZIG_TARGET"
export CXX="zig c++ -target $ZIG_TARGET"

go build -buildvcs=false -tags "netgo osusergo" -ldflags="-s -w -extldflags '-static' -X 'main.Version=${VERSION}'" -o $OUT ./cmd
