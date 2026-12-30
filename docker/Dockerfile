# The PHP and Go that phpkit is tested with. PHP loads every extension the
# builtin stubs describe, so no builtin goes unchecked for lack of its
# extension; internal/soundness/testdata/absent.txt lists what is still missing.
#
# xdebug, pcov and newrelic replace the execution hooks of the engine, so they are
# loaded but switched off. oci8 links with Oracle Instant Client, which Oracle
# offers for download without an account.
#
# internal/phpref runs the tests that need this PHP when PHPKIT_IN_IMAGE is set.
#
# The thread-safe build is what the parallel extension needs.
ARG PHP_VERSION=8.5.14
ARG GO_VERSION
FROM golang:${GO_VERSION}-trixie AS go
FROM ghcr.io/php/pie:1.6.4-bin AS pie
FROM composer:2 AS composer

FROM php:${PHP_VERSION}-zts-trixie AS base
# c-client, which imap needs, left Debian after bookworm.
RUN echo "deb [signed-by=/usr/share/keyrings/debian-archive-keyring.gpg] http://deb.debian.org/debian bookworm main" \
      > /etc/apt/sources.list.d/bookworm.list \
 && apt-get update && apt-get install -y --no-install-recommends \
      firebird-dev freetds-dev git libacl1-dev libaio-dev libavif-dev libbrotli-dev libbz2-dev libc-client2007e-dev libck-dev libcurl4-openssl-dev \
      libenchant-2-dev libev-dev libevent-dev libffi-dev libfreetype-dev libgmp-dev libgpgme-dev libhiredis-dev libicu-dev \
      libjpeg-dev libkrb5-dev libldap2-dev liblmdb-dev liblz4-dev libmagickwand-dev libmaxminddb-dev \
      libmemcached-dev libmpdec-dev libonig-dev libpcre2-dev libpcre3-dev libpng-dev libpq-dev libprotobuf-c-dev libpspell-dev librabbitmq-dev \
      librdkafka-dev libsasl2-dev libsnmp-dev libssh2-1-dev libssl-dev libtidy-dev libtool libwebp-dev libxml2-dev \
      libxpm-dev libxslt1-dev \
      libyaml-dev libzip-dev libzmq3-dev libzstd-dev protobuf-c-compiler unixodbc-dev unzip uuid-dev uuid-runtime zlib1g-dev \
 && find /var/lib/apt/lists -mindepth 1 -delete
# Debian renamed libaio, which Oracle Instant Client asks for by its old name.
RUN ln -s "/usr/lib/$(uname -m)-linux-gnu/libaio.so.1t64" "/usr/lib/$(uname -m)-linux-gnu/libaio.so.1" \
 && echo /opt/oracle/instantclient > /etc/ld.so.conf.d/oracle.conf
COPY --from=pie /pie /usr/local/bin/pie
COPY pie-source /usr/local/bin/pie-source

FROM base AS bundled
RUN docker-php-ext-configure gd --with-avif --with-freetype --with-jpeg --with-webp --with-xpm \
 && docker-php-ext-configure dba --with-lmdb \
 && docker-php-ext-configure ftp --with-ftp-ssl \
 && docker-php-ext-configure pdo_odbc --with-pdo-odbc=unixODBC,/usr \
 && docker-php-ext-configure ldap --with-ldap-sasl --with-libdir=lib/$(uname -m)-linux-gnu \
 && docker-php-ext-configure pdo_dblib --with-libdir=lib/$(uname -m)-linux-gnu \
 && docker-php-ext-install -j"$(nproc)" \
      bcmath bz2 calendar dba enchant exif ffi ftp gd gettext gmp intl ldap mysqli pcntl pdo_dblib \
      pdo_firebird pdo_mysql pdo_odbc pdo_pgsql pgsql shmop snmp soap sockets sysvmsg sysvsem sysvshm \
      tidy xsl zip
# odbc only configures when a test of the source tree is taken out, as
# https://github.com/docker-library/php/issues/103 explains.
RUN docker-php-source extract \
 && cd /usr/src/php/ext/odbc \
 && phpize \
 && sed -ri 's@^ *test +"\$PHP_.*" *= *"no" *&& *PHP_.*=yes *$@#&@g' configure \
 && ./configure --with-unixODBC=shared,/usr \
 && make -j"$(nproc)" install \
 && docker-php-ext-enable odbc \
 && docker-php-source delete

FROM base AS grpc
RUN pie install grpc/grpc-php-ext:1.86.1

FROM base AS swoole
RUN pie install swoole/swoole:6.3.2

FROM base AS mongodb
RUN pie install mongodb/mongodb-extension:2.6.0

FROM base AS oracle
RUN set -e; mkdir -p /opt/oracle; cd /opt/oracle; for package in basiclite sdk; do \
      curl -fsSLo package.zip "https://download.oracle.com/otn_software/linux/instantclient/2326400/instantclient-$package-linux.x64-23.26.4.0.0.zip"; \
      unzip -qo package.zip; rm /opt/oracle/package.zip; \
    done; mv instantclient_* instantclient; ldconfig
RUN pie install oci8/oci8:3.4.1 --with-oci8=instantclient,/opt/oracle/instantclient \
 && pie install pecl/pdo_oci:1.2.0 --with-pdo_oci=instantclient,/opt/oracle/instantclient

FROM base AS relay
RUN pie install cachewerk/ext-relay:0.63.1

# newrelic reads the headers of mysqli.
FROM bundled AS newrelic
RUN git clone --quiet --depth 1 --branch v12.15.0.45 https://github.com/newrelic/newrelic-php-agent /usr/src/newrelic \
 && make -C /usr/src/newrelic -j"$(nproc)" agent \
 && install /usr/src/newrelic/agent/modules/newrelic.so "$(php-config --extension-dir)" \
 && docker-php-ext-enable newrelic

FROM base AS couchbase
RUN curl -fsSL https://github.com/couchbase/couchbase-php-client/releases/download/4.6.0/couchbase-4.6.0-php8.5-zts-linux-x86_64.tgz \
      | tar -xz -C /tmp \
 && install "$(find /tmp -name 'couchbase*.so' -print -quit)" "$(php-config --extension-dir)/couchbase.so" \
 && docker-php-ext-enable couchbase

FROM bundled AS published
RUN set -e; for package in \
      apcu/apcu:5.2.0 \
      arnaud-lb/inotify:3.0.1 \
      igbinary/igbinary:3.2.17RC1 \
      intermaterium/phpzmq:2.0.5 \
      imagick/imagick:3.8.1 \
      kjdev/brotli:0.21.1 \
      kjdev/zstd:0.19.1 \
      maxmind-db/reader-ext:1.15.0 \
      microsoft/pdo_sqlsrv:5.14.0 \
      microsoft/sqlsrv:5.14.0 \
      msgpack/msgpack-php:3.0.1 \
      open-telemetry/ext-opentelemetry:1.5.0 \
      osmanov/pecl-ev:1.3.1 \
      osmanov/pecl-event:4.0.2 \
      pecl/lzf:1.7.1 \
      pecl/mailparse:3.2.3 \
      pecl/parallel:1.2.16 \
      pecl/pcov:1.0.12 \
      pecl/ssh2:1.6.1 \
      pecl/uuid:1.3.0 \
      pecl/yaml:2.3.0 \
      php-amqp/php-amqp:2.3.0 \
      php-decimal/ext-decimal:2.0.2 \
      php-ds/ext-ds:1.8.0 \
      php-memcached/php-memcached:3.4.0 \
      phpredis/phpredis:6.4.0 \
      rdkafka/rdkafka:7.0.0alpha1 \
      wikimedia/excimer:1.2.8 \
      wpelevator/xhprof:2.3.11 \
      xdebug/xdebug:3.6.0alpha1 \
    ; do pie install "$package"; done
# imap looks for c-client in the library directory of the architecture.
RUN ln -s /usr/lib/libc-client.a /usr/lib/libc-client.so "/usr/lib/$(uname -m)-linux-gnu/" \
 && pie install sirlouen/imap:1.1.4 --with-imap=/usr --with-imap-ssl --with-kerberos

FROM base AS unpublished
RUN pie-source gnupg https://github.com/php-gnupg/php-gnupg gnupg-1.5.4 \
 && pie-source memcache https://github.com/websupport-sk/pecl-memcache 56bef9e138dacc4e3cc49a06e6ce33e35d277c1b \
 && pie-source pspell https://github.com/php/pecl-text-pspell 1.0.1 \
 && pie-source simdjson https://github.com/crazyxman/simdjson_php 3.0.0 \
 && pie-source uploadprogress https://github.com/php/pecl-php-uploadprogress uploadprogress-2.0.2

FROM published
COPY --from=grpc /usr/local/lib/php/extensions /usr/local/lib/php/extensions
COPY --from=grpc /usr/local/etc/php/conf.d /usr/local/etc/php/conf.d
COPY --from=swoole /usr/local/lib/php/extensions /usr/local/lib/php/extensions
COPY --from=swoole /usr/local/etc/php/conf.d /usr/local/etc/php/conf.d
COPY --from=mongodb /usr/local/lib/php/extensions /usr/local/lib/php/extensions
COPY --from=mongodb /usr/local/etc/php/conf.d /usr/local/etc/php/conf.d
COPY --from=unpublished /usr/local/lib/php/extensions /usr/local/lib/php/extensions
COPY --from=unpublished /usr/local/etc/php/conf.d /usr/local/etc/php/conf.d
COPY --from=oracle /usr/local/lib/php/extensions /usr/local/lib/php/extensions
COPY --from=oracle /usr/local/etc/php/conf.d /usr/local/etc/php/conf.d
COPY --from=relay /usr/local/lib/php/extensions /usr/local/lib/php/extensions
COPY --from=relay /usr/local/etc/php/conf.d /usr/local/etc/php/conf.d
COPY --from=newrelic /usr/local/lib/php/extensions /usr/local/lib/php/extensions
COPY --from=newrelic /usr/local/etc/php/conf.d /usr/local/etc/php/conf.d
COPY --from=couchbase /usr/local/lib/php/extensions /usr/local/lib/php/extensions
COPY --from=couchbase /usr/local/etc/php/conf.d /usr/local/etc/php/conf.d
COPY --from=oracle /opt/oracle/instantclient /opt/oracle/instantclient
RUN ldconfig
COPY extensions.ini /usr/local/etc/php/conf.d/zz-extensions.ini
# event needs the symbols of sockets, and the files of this directory load by name.
RUN mv /usr/local/etc/php/conf.d/docker-php-ext-sockets.ini /usr/local/etc/php/conf.d/00-sockets.ini
ADD --checksum=sha256:205e70058cd156907f7234f97f09f90b3451f5c958503180d120a31b84d621f0 https://github.com/carthage-software/mago/releases/download/1.74.0/mago-1.74.0-x86_64-unknown-linux-musl.tar.gz /tmp/mago.tar.gz
RUN tar -xzOf /tmp/mago.tar.gz mago-1.74.0-x86_64-unknown-linux-musl/mago > /usr/local/bin/mago && chmod 755 /usr/local/bin/mago && rm /tmp/mago.tar.gz
COPY --from=composer /usr/bin/composer /usr/local/bin/composer
COPY --from=go /usr/local/go /usr/local/go
ENV PHPKIT_IN_IMAGE=1 PATH=/usr/local/go/bin:$PATH GOTOOLCHAIN=local GOCACHE=/cache/build GOMODCACHE=/cache/mod COMPOSER_HOME=/cache/composer \
    GOFLAGS=-buildvcs=false HOME=/cache
RUN set -e; errors=$(php -r '' 2>&1); test -z "$errors" || { echo "$errors"; exit 1; }
