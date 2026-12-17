###############################################################################
# Rootless container for Snowmageddon
###############################################################################
# Stage 1: Builder
###############################################################################
FROM golang:1.27 AS builder

WORKDIR /build

# copy go modules before build to take advantage of layer caching.
COPY go.mod go.sum /build/
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -trimpath \
	-ldflags "-s -w -X main.commit=$(git rev-parse HEAD)" \
	-o snowmageddon main.go


###############################################################################
# Stage 2: Result
###############################################################################
FROM scratch

# copy minimal shadow utils user database.
COPY --chown=0:0 build/etc /etc

# configure binary to run as an unprivileged user.
USER 65534:65534
ENV UID=65534 GID=65534 USER=nobody GROUP=nobody

# copy root certificate authorities and time zone data expected by Go runtime.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

COPY --from=builder /build/snowmageddon /

ENTRYPOINT [ "/snowmageddon" ]
