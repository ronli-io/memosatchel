FROM golang:1.26.12-trixie@sha256:b2c8c53becd3d01a624909c470eb30447fd04bbdd6785b24dfc6ec9842f73045
RUN apt-get update && apt-get install -y --no-install-recommends libssl-dev tcl libsecret-1-dev pkg-config dbus-daemon libglib2.0-bin gnome-keyring
WORKDIR /build
RUN curl -fsSL --retry 3 https://github.com/sqlcipher/sqlcipher/archive/refs/tags/v4.22.0.tar.gz -o cipher.tar.gz && \
    echo 'da37fa00352b7f95fbea49edbe564bceb6279ba780fe011caf6c3bf4d9807089  cipher.tar.gz' | sha256sum -c - && \
    tar -xzf cipher.tar.gz --strip-components=1 && \
    ./configure --disable-tcl --with-tempstore=yes --prefix=/opt/cipher \
      CFLAGS="-O2 -DSQLITE_HAS_CODEC -DSQLITE_ENABLE_FTS5 -DSQLITE_ENABLE_COLUMN_METADATA -DSQLITE_EXTRA_INIT=sqlcipher_extra_init -DSQLITE_EXTRA_SHUTDOWN=sqlcipher_extra_shutdown" \
      LDFLAGS="-lcrypto" && make -j4 && make install
# The private prefix supplies the driver's -lsqlite3, never the system SQLite.
ENV GOTOOLCHAIN=local CGO_ENABLED=1 GOFLAGS="-tags=libsqlite3" \
    CGO_CFLAGS="-I/opt/cipher/include" CGO_LDFLAGS="-L/opt/cipher/lib -Wl,-rpath,/opt/cipher/lib" \
    GOMODCACHE=/go/pkg/mod
WORKDIR /deps
COPY go.mod go.sum ./
RUN go mod download && go mod verify
ENV GOPROXY=off HOME=/tmp GOCACHE=/tmp/cache
USER 65534:65534
WORKDIR /tmp
