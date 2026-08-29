FROM golang:latest

RUN apt-get update && apt-get install -y wget xz-utils flex bison make

RUN wget https://ziglang.org/download/0.13.0/zig-linux-x86_64-0.13.0.tar.xz && \
    tar -xf zig-linux-x86_64-0.13.0.tar.xz -C /opt && \
    ln -s /opt/zig-linux-x86_64-0.13.0/zig /usr/local/bin/zig

RUN wget https://www.tcpdump.org/release/libpcap-1.10.4.tar.gz && \
    tar -xf libpcap-1.10.4.tar.gz -C /opt

COPY scripts/zig-build.sh /build.sh
RUN chmod +x /build.sh
