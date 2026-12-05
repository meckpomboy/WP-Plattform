# One image per supported PHP version: wpp-wordpress:php8.4 and wpp-wordpress:php8.3
ARG PHP_VERSION=8.4
FROM wordpress:php${PHP_VERSION}-apache

ARG WP_CLI_VERSION=3.0.1
ARG WP_CLI_SHA512=1483f4d6e463633adf961044b8dee3d231e74a5b44351cc37705ae42d48314262bd8f026218347211fab8b515d270f678d9665b97359de90c050403c70b6b66d

RUN apt-get update \
 && apt-get install -y --no-install-recommends rsync \
 && rm -rf /var/lib/apt/lists/*

RUN curl -fsSL -o /usr/local/bin/wp "https://github.com/wp-cli/wp-cli/releases/download/v${WP_CLI_VERSION}/wp-cli-${WP_CLI_VERSION}.phar" \
 && echo "${WP_CLI_SHA512}  /usr/local/bin/wp" | sha512sum -c - \
 && chmod 0755 /usr/local/bin/wp

COPY php-limits.ini /usr/local/etc/php/conf.d/wpp-limits.ini
COPY apache-hardening.conf /etc/apache2/conf-enabled/wpp-hardening.conf
