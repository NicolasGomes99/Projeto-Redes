#!/bin/bash
set -e

APP_NAME="$(basename "$PWD")"
DIST_DIR="dist"
VERSION=$(cat VERSION 2>/dev/null || echo "0.1.0")

echo "============================================================"
echo "🚀 INICIANDO BUILD CROSS-COMPILATION (CGO/Libpcap)"
echo "============================================================"

mkdir -p "$DIST_DIR"

echo "1. Instalando xgo (CLI wrapper)..."
go install src.techknowlogick.com/xgo@latest
export PATH="$PATH:$(go env GOPATH)/bin"

echo "2. Preparando imagem Docker de compilação (xgo) com Libpcap/WinPcap..."
cat << 'DOCKERFILE' > Dockerfile.cross
FROM crazymax/xgo:latest

RUN dpkg --add-architecture arm64 && \
    sed -i 's/Types: deb/Types: deb\nArchitectures: amd64/g' /etc/apt/sources.list.d/ubuntu.sources && \
    echo "Types: deb" > /etc/apt/sources.list.d/ubuntu-ports.sources && \
    echo "URIs: http://ports.ubuntu.com/ubuntu-ports/" >> /etc/apt/sources.list.d/ubuntu-ports.sources && \
    echo "Suites: noble noble-updates noble-backports" >> /etc/apt/sources.list.d/ubuntu-ports.sources && \
    echo "Components: main restricted universe multiverse" >> /etc/apt/sources.list.d/ubuntu-ports.sources && \
    echo "Signed-By: /usr/share/keyrings/ubuntu-archive-keyring.gpg" >> /etc/apt/sources.list.d/ubuntu-ports.sources && \
    echo "Architectures: arm64" >> /etc/apt/sources.list.d/ubuntu-ports.sources
RUN apt-get update && apt-get install -y libpcap-dev libpcap-dev:arm64 wget unzip

# Para Windows, baixar WpdPack (WinPcap Developer's Pack)
RUN wget -q https://www.winpcap.org/install/bin/WpdPack_4_1_2.zip -O /tmp/WpdPack.zip && \
    unzip -q /tmp/WpdPack.zip -d /tmp/ && \
    cp -r /tmp/WpdPack/Include/* /usr/x86_64-w64-mingw32/include/ && \
    cp -r /tmp/WpdPack/Lib/x64/* /usr/x86_64-w64-mingw32/lib/ || true
DOCKERFILE

docker build -t argos-cross-builder -f Dockerfile.cross .

echo "3. Compilando para Windows e macOS (via xgo)..."
xgo -image argos-cross-builder \
    -targets="windows/amd64,darwin/amd64,darwin/arm64" \
    -out "$DIST_DIR/$APP_NAME" \
    -ldflags="-s -w -X 'main.Version=${VERSION}'" \
    ./cmd

echo "4. Renomeando artefatos Windows/macOS..."
cd "$DIST_DIR"
for file in ${APP_NAME}-*; do
    mv -n "$file" "${file//-cmd/}" 2>/dev/null || true
done
cd ..

echo "5. Preparando imagem Docker (Zig) para Linux 100% estático..."
cat << 'ZIG_DOCKERFILE' > Dockerfile.zig
FROM golang:latest

RUN apt-get update && apt-get install -y wget xz-utils flex bison make

RUN wget https://ziglang.org/download/0.13.0/zig-linux-x86_64-0.13.0.tar.xz && \
    tar -xf zig-linux-x86_64-0.13.0.tar.xz -C /opt && \
    ln -s /opt/zig-linux-x86_64-0.13.0/zig /usr/local/bin/zig

RUN wget https://www.tcpdump.org/release/libpcap-1.10.4.tar.gz && \
    tar -xf libpcap-1.10.4.tar.gz -C /opt

COPY scripts/zig-build.sh /build.sh
RUN chmod +x /build.sh
ZIG_DOCKERFILE

cat << 'ZIG_BUILD' > scripts/zig-build.sh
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
ZIG_BUILD
chmod +x scripts/zig-build.sh

docker build -t argos-zig-builder -f Dockerfile.zig .

echo "6. Compilando para Linux (AMD64 e ARM64) 100% estaticamente via Zig MUSL..."
docker run --rm -v "$PWD:/app" argos-zig-builder /build.sh aarch64-linux-musl linux arm64 "dist/${APP_NAME}-linux-arm64" "$VERSION"
docker run --rm -v "$PWD:/app" argos-zig-builder /build.sh x86_64-linux-musl linux amd64 "dist/${APP_NAME}-linux-amd64" "$VERSION"

echo "7. Gerando checksums..."
cd "$DIST_DIR"
sha256sum argos-net-mapper-* > checksums.txt 2>/dev/null || shasum -a 256 argos-net-mapper-* > checksums.txt
cd ..

echo "✅ Binários gerados com sucesso na pasta $DIST_DIR/"
