FROM alpine:3.21
RUN apk add --no-cache git coreutils && addgroup -S dot && adduser -S -G dot dot
COPY config/dot/inspect.sh /usr/local/bin/dot-inspect
RUN chmod 0555 /usr/local/bin/dot-inspect
USER dot
WORKDIR /workspace
ENTRYPOINT ["/usr/local/bin/dot-inspect"]
