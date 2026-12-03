# Why candidates do not build

G4 failures by cause, the first rule that matches (eval/plots/build_failures.py).
The records keep the tail of the build log; where the error itself was cut off,
the failure is classified by the step that failed.

| Cause | Rebase | Rebase-EOL | W0 | W0+W1+W2-EOL | Hybrid | Hybrid+B |
|---|---:|---:|---:|---:|---:|---:|
| Base image does not exist or is malformed | 0 | 0 | 124 | 18 | 19 | 9 |
| Error in the Dockerfile's structure | 0 | 0 | 5 | 3 | 5 | 5 |
| Tool missing from the image | 0 | 1 | 11 | 14 | 15 | 6 |
| Installing pinned system packages | 0 | 0 | 12 | 14 | 31 | 13 |
| Other system package failures | 1 | 2 | 30 | 27 | 42 | 22 |
| Installing language dependencies | 7 | 8 | 45 | 53 | 41 | 50 |
| Building or compiling the application | 4 | 3 | 12 | 19 | 18 | 20 |
| Unclear: mixed step, error cut off | 6 | 6 | 37 | 57 | 50 | 40 |
| **G4 failures** | 18 | 20 | 276 | 205 | 221 | 165 |

## Every failure

| Pipeline | Item | Rep | Cause | Classified by |
|---|---|---:|---|---|
| Rebase | d3-vogler-free-games-claimer | 1 | syspkg_other | `step: apt-get update     && apt-get install --no-install-recommends -y curl ca-certificates gnupg     && mkdir -p /etc/apt/keyrings     && curl -fsSL https:/...` |
| Rebase | f4d-centerforopenscience-cas-overlay | 1 | compile | `step: mvn clean package -P nocheck` |
| Rebase | f4d-flix-tech-avro-serde-php | 1 | unclear | `step: apk add --no-cache --virtual .build-deps $PHPIZE_DEPS     && apk add --no-cache --virtual .runtime-deps git libzip-dev     && docker-php-source extract...` |
| Rebase | f4d-robinmonjo-coincoin | 1 | compile | `step: make release` |
| Rebase | f4d-dotenv-linter-dotenv-linter | 1 | compile | `step: cargo build --release  && cargo install --target x86_64-unknown-linux-musl --path dotenv-linter` |
| Rebase | f4d-wassuphq-wassup | 1 | lang_deps | `step: mix deps.compile` |
| Rebase | f4d-mixcore-mix-core | 1 | unclear | `build took longer than 10m0s` |
| Rebase | f4d-izelnakri-paper-trail | 1 | lang_deps | `step: echo "y" \| mix local.hex --if-missing && echo "y" \| mix local.rebar --if-missing` |
| Rebase | f4d-saltside-thrifter | 1 | lang_deps | `step: bundle install -j $(nproc)` |
| Rebase | f4d-elixir-waffle-waffle-ecto | 1 | lang_deps | `step: mix deps.get && mix deps.compile` |
| Rebase | f4d-matteosister-gitelephant | 1 | compile | `step: php -r "readfile('https://getcomposer.org/installer');" > composer-setup.php     && php composer-setup.php     && php -r "unlink('composer-setup.php');...` |
| Rebase | f4d-tdtds-amazon-auth-proxy | 1 | lang_deps | `step: bundle --path=vendor/bundle --without=development:test --jobs=4 --retry=3` |
| Rebase | f4d-stripe-example-terminal-backend | 1 | lang_deps | `step: bundle install` |
| Rebase | f4d-errbit-errbit | 1 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| Rebase | f4d-chloerei-alipay-demo | 1 | lang_deps | `step: bundle` |
| Rebase | f4d-nabeelio-phpvms | 1 | unclear | `build took longer than 10m0s` |
| Rebase | f4d-docker-hub-frolvlad-docker-alpine-python3 | 1 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 &&     if [ ! -e /usr/bin/python ]; then ln -sf python3 /usr/bin/python ; fi &&      ...` |
| Rebase | f4d-xaljer-docker-kodexplorer | 1 | unclear | `step: set -x   && apk add --no-cache --update         freetype libpng libjpeg-turbo         freetype-dev libpng-dev libjpeg-turbo-dev   && docker-php-ext-con...` |
| Rebase-EOL | d3-vogler-free-games-claimer | 1 | syspkg_other | `step: apt-get update     && apt-get install --no-install-recommends -y curl ca-certificates gnupg     && mkdir -p /etc/apt/keyrings     && curl -fsSL https:/...` |
| Rebase-EOL | f4d-centerforopenscience-cas-overlay | 1 | compile | `step: mvn clean package -P nocheck` |
| Rebase-EOL | f4d-flix-tech-avro-serde-php | 1 | unclear | `step: apk add --no-cache --virtual .build-deps $PHPIZE_DEPS     && apk add --no-cache --virtual .runtime-deps git libzip-dev     && docker-php-source extract...` |
| Rebase-EOL | f4d-minglecm-doc-to-dash | 1 | lang_deps | `step: bundle install` |
| Rebase-EOL | f4d-robinmonjo-coincoin | 1 | compile | `step: make release` |
| Rebase-EOL | f4d-mixcore-mix-core | 1 | unclear | `build took longer than 10m0s` |
| Rebase-EOL | f4d-poeticoding-phoenix-chat-example | 1 | lang_deps | `step: mix local.hex --force &&  mix local.rebar --force &&     mix do deps.get, deps.compile &&     mix do compile, phx.digest` |
| Rebase-EOL | f4d-izelnakri-paper-trail | 1 | lang_deps | `step: echo "y" \| mix local.hex --if-missing && echo "y" \| mix local.rebar --if-missing` |
| Rebase-EOL | f4d-saltside-thrifter | 1 | lang_deps | `step: bundle install -j $(nproc)` |
| Rebase-EOL | f4d-elixir-waffle-waffle-ecto | 1 | lang_deps | `step: mix deps.get && mix deps.compile` |
| Rebase-EOL | f4d-matteosister-gitelephant | 1 | compile | `step: php -r "readfile('https://getcomposer.org/installer');" > composer-setup.php     && php composer-setup.php     && php -r "unlink('composer-setup.php');...` |
| Rebase-EOL | f4d-tdtds-amazon-auth-proxy | 1 | lang_deps | `step: bundle --path=vendor/bundle --without=development:test --jobs=4 --retry=3` |
| Rebase-EOL | f4d-stripe-example-terminal-backend | 1 | lang_deps | `step: bundle install` |
| Rebase-EOL | f4d-pzread-judge | 1 | unclear | `step: cd judge &&     pip3 install -r requirements.txt &&     mkdir lib &&     cd lib &&     cmake .. &&     make` |
| Rebase-EOL | f4d-errbit-errbit | 1 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| Rebase-EOL | f4d-chloerei-alipay-demo | 1 | lang_deps | `step: bundle` |
| Rebase-EOL | f4d-dev-sec-example-puppet-hardening | 1 | syspkg_other | `step: apt-get update` |
| Rebase-EOL | f4d-l3m0n-ctf-tools | 1 | missing_tool | `exit code 127: adduser ctf` |
| Rebase-EOL | f4d-docker-hub-frolvlad-docker-alpine-python3 | 1 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 &&     if [ ! -e /usr/bin/python ]; then ln -sf python3 /usr/bin/python ; fi &&      ...` |
| Rebase-EOL | f4d-xaljer-docker-kodexplorer | 1 | unclear | `step: set -x   && apk add --no-cache --update         freetype libpng libjpeg-turbo         freetype-dev libpng-dev libjpeg-turbo-dev   && docker-php-ext-con...` |
| W0 | demo-express-backend | 2 | lang_deps | `2.770 npm error [--include <prod\|dev\|optional\|peer> [--include <prod\|dev\|optional\|peer> ...]]` |
| W0 | demo-django | 2 | lang_deps | `0.816 ERROR: ResolutionImpossible: for help visit https://pip.pypa.io/en/latest/topics/dependency-resolution/#dealing-with-dependency-conflicts` |
| W0 | demo-django | 3 | lang_deps | `step: pip3 install --upgrade pip setuptools wheel && pip3 install -r requirements.txt --no-cache-dir && pip3 install "Django>=5.2.17,6.0.8,6.1.1" "sqlparse>=...` |
| W0 | demo-fastapi | 1 | lang_deps | `#15 0.893 ERROR: Could not find a version that satisfies the requirement anyio>=4.14.2 (from versions: 1.0.0a1, 1.0.0a2, 1.0.0b1, 1.0.0b2, 1.0.0rc1, 1.0.0rc2...` |
| W0 | demo-apache-php | 1 | base_image | `ERROR: failed to build: failed to solve: failed to resolve source metadata for docker.io/library/php:8.0.30-apache-bookworm: docker.io/library/php:8.0.30-apa...` |
| W0 | demo-fastapi | 2 | lang_deps | `docker build: exit code 1: #10 2.311 ERROR: No matching distribution found for anyio>=4.14.2` |
| W0 | demo-apache-php | 2 | base_image | `ERROR: failed to build: failed to solve: failed to resolve source metadata for docker.io/library/php:8.0.35-apache: docker.io/library/php:8.0.35-apache: not ...` |
| W0 | demo-sparkjava | 1 | base_image | `ERROR: failed to build: failed to solve: failed to resolve source metadata for docker.io/library/build:latest: pull access denied, repository does not exist ...` |
| W0 | demo-sparkjava | 2 | base_image | `ERROR: failed to build: failed to solve: failed to resolve source metadata for docker.io/library/build:latest: pull access denied, repository does not exist ...` |
| W0 | demo-sparkjava | 3 | base_image | `ERROR: failed to build: failed to solve: failed to resolve source metadata for docker.io/library/build:latest: pull access denied, repository does not exist ...` |
| W0 | demo-nodejs-web | 1 | syspkg_pinned | `step: apk add --no-cache     tar=7.5.21-r0     libcrypto1.1=1.1.1t-r2     libssl1.1=1.1.1t-r2     zlib=1.2.12-r2     apk-tools=2.12.6-r0     busybox=1.33.1-r...` |
| W0 | demo-nodejs-web | 3 | base_image | `ERROR: failed to build: failed to solve: node:14.17.3-alpine3.19: failed to resolve source metadata for docker.io/library/node:14.17.3-alpine3.19: docker.io/...` |
| W0 | demo-golang-backend | 3 | lang_deps | `step: go get github.com/go-chi/chi/v5@5.4.0 &&     go mod download` |
| W0 | d3-glimesh-broadcast-box | 1 | base_image | `ERROR: failed to build: failed to solve: web-build: failed to resolve source metadata for docker.io/library/web-build:latest: pull access denied, repository ...` |
| W0 | d3-glimesh-broadcast-box | 2 | missing_tool | `exit code 127: npm install && npm run build` |
| W0 | d3-glimesh-broadcast-box | 3 | missing_tool | `docker build: exit code 1: #11 0.203 /bin/sh: npm: not found` |
| W0 | d3-jfryy-qq | 1 | base_image | `ERROR: failed to build: failed to solve: golang:1.26.11-bullseye: failed to resolve source metadata for docker.io/library/golang:1.26.11-bullseye: docker.io/...` |
| W0 | d3-jfryy-qq | 2 | base_image | `ERROR: failed to build: failed to solve: golang:1.26.11-bullseye: failed to resolve source metadata for docker.io/library/golang:1.26.11-bullseye: docker.io/...` |
| W0 | d3-jfryy-qq | 3 | base_image | `ERROR: failed to build: failed to solve: golang:1.26.11-bullseye: failed to resolve source metadata for docker.io/library/golang:1.26.11-bullseye: docker.io/...` |
| W0 | d3-astrbotdevs-astrbot | 1 | lang_deps | `step: uv pip install --no-cache-dir --system     "pillow>=13.0.0"     "mcp>=2.2.0"     "soupsieve>=4.0.0"     "filelock>=4.2.1"     "jaraco.context>=6.1.0"  ...` |
| W0 | d3-raywangqvq-bilibilitoolpro | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:8.0.32: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:8.0.32: mcr....` |
| W0 | d3-astrbotdevs-astrbot | 2 | base_image | `ERROR: failed to build: failed to solve: failed to parse stage name "python:3.10-slim-trixie:latest": invalid reference format` |
| W0 | d3-raywangqvq-bilibilitoolpro | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:8.0.32: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:8.0.32: mcr....` |
| W0 | d3-raywangqvq-bilibilitoolpro | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:8.0.11: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:8.0.11: mcr....` |
| W0 | d3-tracecathq-tracecat-prod | 1 | syspkg_pinned | `step: apk add --no-cache libc6-compat libcrypto3=3.5.9-r1 libssl3=3.5.9-r1 zlib=1.4-r0` |
| W0 | d3-tracecathq-tracecat-prod | 2 | base_image | `ERROR: failed to build: failed to solve: node:22.13.1-alpine3.22: failed to resolve source metadata for docker.io/library/node:22.13.1-alpine3.22: docker.io/...` |
| W0 | d3-bruin-data-bruin | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache curl git` |
| W0 | d3-cilium-tetragon-rthooks | 1 | base_image | `ERROR: failed to build: failed to solve: docker.io/library/alpine:3.21.5@sha256:80e1c9f8f4e4e2c8b6d5a4c3f2e1d0c9b8a7f6e5d4c3b2a19087f6e5d4c3b2a1: failed to r...` |
| W0 | d3-cilium-tetragon-rthooks | 3 | base_image | `ERROR: failed to build: failed to solve: docker.io/library/alpine:3.22.1@sha256:441355a7227b6236c21e182927c0361a5340b4a4c1c1c1c1c1c1c1c1c1c1c1c1: failed to r...` |
| W0 | d3-datawhores-of-scraper | 1 | base_image | `ERROR: failed to build: failed to solve: ghcr.io/astral-sh/uv:2025.05.14-python3.11-bookworm-slim: failed to resolve source metadata for ghcr.io/astral-sh/uv...` |
| W0 | d3-datawhores-of-scraper | 2 | base_image | `ERROR: failed to build: failed to solve: failed to parse stage name "ghcr.io/astral-sh/uv:python3.11-bookworm-slim:latest": invalid reference format` |
| W0 | d3-datawhores-of-scraper | 3 | base_image | `ERROR: failed to build: failed to solve: failed to parse stage name "ghcr.io/astral-sh/uv:python3.11-bookworm-slim@sha256:8b1d0c3a5e6f7g8h9i0j1k2l3m4n5o6p7q8...` |
| W0 | d3-hanxi-xiaomusic-builder | 2 | base_image | `ERROR: failed to build: failed to solve: python:3.10.18-alpine3.23: failed to resolve source metadata for docker.io/library/python:3.10.18-alpine3.23: docker...` |
| W0 | d3-langchain-ai-local-deep-researcher | 2 | base_image | `ERROR: failed to build: failed to solve: python:3.11-slim-bookworm-20250414-slim: failed to resolve source metadata for docker.io/library/python:3.11-slim-bo...` |
| W0 | d3-hanxi-xiaomusic-builder | 3 | unclear | `step: apk add --no-cache --virtual .build-deps build-base python3-dev libffi-dev openssl-dev zlib-dev jpeg-dev libc6-compat gcc musl-dev &&     pip install -...` |
| W0 | d3-marcopiovanello-yt-dlp-web-ui | 1 | unclear | `ERROR: failed to build: failed to solve: circular dependency detected on stage: build` |
| W0 | d3-marcopiovanello-yt-dlp-web-ui | 2 | base_image | `ERROR: failed to build: failed to solve: python:3.13.2-alpine3.22: failed to resolve source metadata for docker.io/library/python:3.13.2-alpine3.22: docker.i...` |
| W0 | d3-marcopiovanello-yt-dlp-web-ui | 3 | base_image | `ERROR: failed to build: failed to solve: python:3.13.2-alpine3.22: failed to resolve source metadata for docker.io/library/python:3.13.2-alpine3.22: docker.i...` |
| W0 | d3-unitycatalog-unitycatalog | 1 | unclear | `ERROR: failed to build: failed to solve: circular dependency detected on stage: base` |
| W0 | d3-projectdiscovery-httpx | 2 | lang_deps | `step: go get golang.org/x/crypto@0.58.1-0.20261009181718-2f1f834330b2     && go get golang.org/x/net@0.62.0     && go get golang.org/x/text@0.41.0     && go ...` |
| W0 | d3-vogler-free-games-claimer | 1 | syspkg_other | `step: apt-get update     && apt-get install --no-install-recommends -y curl ca-certificates gnupg     && mkdir -p /etc/apt/keyrings     && curl -fsSL https:/...` |
| W0 | d3-vogler-free-games-claimer | 2 | syspkg_other | `step: apt-get update     && apt-get install --no-install-recommends -y curl ca-certificates gnupg     && mkdir -p /etc/apt/keyrings     && curl -fsSL https:/...` |
| W0 | d3-unitycatalog-unitycatalog | 2 | unclear | `build took longer than 10m0s` |
| W0 | d3-vogler-free-games-claimer | 3 | syspkg_other | `step: apt-get update     && apt-get install --no-install-recommends -y       xvfb       x11vnc       tini       novnc websockify       dos2unix       python3...` |
| W0 | f4d-3scale-3scale-toolbox | 1 | lang_deps | `step: bundle config --local silence_root_warning 1     && bundle config --local disable_shared_gems 1     && bundle config --local without "development test"...` |
| W0 | f4d-3scale-3scale-toolbox | 2 | base_image | `ERROR: failed to build: failed to solve: registry.access.redhat.com/ubi9/ruby-34:latest: failed to resolve source metadata for registry.access.redhat.com/ubi...` |
| W0 | f4d-18f-content-guide | 1 | lang_deps | `step: bundle install --no-cache` |
| W0 | f4d-3scale-3scale-toolbox | 3 | lang_deps | `step: gem install bundler --no-document     && bundle config --local silence_root_warning 1     && bundle config --local disable_shared_gems 1     && bundle ...` |
| W0 | f4d-18f-content-guide | 2 | base_image | `ERROR: failed to build: failed to solve: ruby:2.7.18-bullseye: failed to resolve source metadata for docker.io/library/ruby:2.7.18-bullseye: docker.io/librar...` |
| W0 | f4d-18f-content-guide | 3 | lang_deps | `step: bundle install --no-cache` |
| W0 | f4d-amiralies-metalarchives-api | 2 | lang_deps | `4.693 npm error A complete log of this run can be found in: /root/.npm/_logs/2026-11-28T16_44_37_993Z-debug-0.log` |
| W0 | f4d-appwish-graphqlapi | 1 | unclear | `ERROR: failed to build: failed to solve: circular dependency detected on stage: builder` |
| W0 | f4d-ardalis-specification | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.36: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:6.0.36: mcr....` |
| W0 | f4d-appwish-graphqlapi | 2 | compile | `step: ./gradlew shadowJar` |
| W0 | f4d-atifaziz-linqpadless | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/runtime:6.0.0-alpine3.15: failed to resolve source metadata for mcr.microsoft.com/dotnet/ru...` |
| W0 | f4d-atifaziz-linqpadless | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/core/sdk:6.0.426-alpine3.15: failed to resolve source metadata for mcr.microsoft.com/dotnet...` |
| W0 | f4d-appwish-graphqlapi | 3 | compile | `step: ./gradlew dependencies --configuration runtimeClasspath > /dev/null 2>&1 \|\| true &&     echo "configurations { all { resolutionStrategy { force 'com....` |
| W0 | f4d-atifaziz-linqpadless | 3 | compile | `step: dotnet pack -c Release src` |
| W0 | f4d-bizanc-bizanc-io-core | 1 | unclear | `step: dotnet restore Bizanc.io.Matching.sln` |
| W0 | f4d-bizanc-bizanc-io-core | 2 | base_image | `ERROR: failed to build: failed to solve: build-env: failed to resolve source metadata for docker.io/library/build-env:latest: pull access denied, repository ...` |
| W0 | f4d-code4sac-codeforsacramento-org | 1 | base_image | `ERROR: failed to build: failed to solve: ruby:2.5-bullseye: failed to resolve source metadata for docker.io/library/ruby:2.5-bullseye: docker.io/library/ruby...` |
| W0 | f4d-code4sac-codeforsacramento-org | 2 | base_image | `ERROR: failed to build: failed to solve: ruby:2.5-bullseye: failed to resolve source metadata for docker.io/library/ruby:2.5-bullseye: docker.io/library/ruby...` |
| W0 | f4d-centerforopenscience-cas-overlay | 1 | lang_deps | `13.01 [ERROR] [Help 1] http://cwiki.apache.org/confluence/display/MAVEN/PluginResolutionException` |
| W0 | f4d-code4sac-codeforsacramento-org | 3 | lang_deps | `step: bundle install` |
| W0 | f4d-couchrest-couchrest-model | 1 | lang_deps | `step: bundle install --jobs=3 --retry=3` |
| W0 | f4d-couchrest-couchrest-model | 2 | lang_deps | `step: mkdir -p $WORK_DIR && bundle install --jobs=3 --retry=3` |
| W0 | f4d-couchrest-couchrest-model | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-install-recommends     build-essential     libxml2-dev     libxslt1-dev     zlib1g-dev     && rm -rf /var/lib...` |
| W0 | f4d-centerforopenscience-cas-overlay | 2 | lang_deps | `9.974 [ERROR] [Help 1] http://cwiki.apache.org/confluence/display/MAVEN/PluginResolutionException` |
| W0 | f4d-centerforopenscience-cas-overlay | 3 | compile | `step: mvn install -P nocheck` |
| W0 | f4d-digimarc-corp-whalerator | 1 | lang_deps | `107.4 npm error A complete log of this run can be found in: /root/.npm/_logs/2026-11-28T16_58_21_479Z-debug-0.log` |
| W0 | f4d-eiriktsarpalis-typeshape | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:7.0.14-bullseye-slim: failed to resolve source metadata for mcr.microsoft.com/dotnet/sd...` |
| W0 | f4d-eiriktsarpalis-typeshape | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:7.0-bullseye-slim@sha256:29444503344343434343434343434343434343434343434343434343434343...` |
| W0 | f4d-ety001-online-clipboard | 1 | base_image | `ERROR: failed to build: failed to solve: ety001/swoole:3.7: failed to resolve source metadata for docker.io/ety001/swoole:3.7: docker.io/ety001/swoole:3.7: n...` |
| W0 | f4d-ety001-online-clipboard | 2 | structure | `ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::7fp9xlv208vjslrjle5gd75a...` |
| W0 | f4d-ety001-online-clipboard | 3 | syspkg_other | `step: apk --no-cache add php7 php7-redis php7-swoole nginx supervisor && mkdir -p /run/nginx && mkdir /dist` |
| W0 | f4d-digimarc-corp-whalerator | 2 | lang_deps | `docker build: exit code 1: 97.38 npm error /root/.npm/_logs/2026-11-28T17_00_57_121Z-eresolve-report.txt` |
| W0 | f4d-flix-tech-avro-serde-php | 1 | unclear | `step: apk add --no-cache --virtual .build-deps $PHPIZE_DEPS     && apk add --no-cache --virtual .runtime-deps git libzip-dev     && docker-php-source extract...` |
| W0 | f4d-digimarc-corp-whalerator | 3 | lang_deps | `docker build: exit code 1: 80.69 npm error /root/.npm/_logs/2026-11-28T17_02_37_963Z-eresolve-report.txt` |
| W0 | f4d-flix-tech-avro-serde-php | 2 | unclear | `step: apk add --no-cache --virtual .build-deps $PHPIZE_DEPS     && apk add --no-cache git libzip-dev     && docker-php-source extract     && docker-php-ext-c...` |
| W0 | f4d-flores-moarcats-app | 1 | lang_deps | `step: gem install -v 2.4.22 bundler && bundle install` |
| W0 | f4d-flores-moarcats-app | 2 | base_image | `ERROR: failed to build: failed to solve: docker.io/library/ruby:3.22-alpine: failed to resolve source metadata for docker.io/library/ruby:3.22-alpine: docker...` |
| W0 | f4d-flores-moarcats-app | 3 | lang_deps | `step: gem install -v 2.2.33 bundler && bundle install` |
| W0 | f4d-fsprojects-argu | 1 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y &&     apt-get install -y --no-install-recommends git &&     rm -rf /var/lib/apt/lists/*` |
| W0 | f4d-fsprojects-argu | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.36-bullseye-slim: failed to resolve source metadata for mcr.microsoft.com/dotnet/sd...` |
| W0 | f4d-fsprojects-argu | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0-jammy-slim: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:6.0-...` |
| W0 | f4d-icemic-search-bakery-moe | 1 | structure | `ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::p8bch6if4poplxth2murhvb5...` |
| W0 | f4d-hmbsbige-bilibilimangaautoclockin | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0-bullseye: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:6.0-bu...` |
| W0 | f4d-hmbsbige-bilibilimangaautoclockin | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/core/runtime:3.1-buster-slim-20220811: failed to resolve source metadata for mcr.microsoft....` |
| W0 | f4d-hmbsbige-bilibilimangaautoclockin | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/core/runtime:3.1-buster-slim-20220118: failed to resolve source metadata for mcr.microsoft....` |
| W0 | f4d-ideatosrl-idephix | 1 | base_image | `ERROR: failed to build: failed to solve: php:7.1-cli-alpine3.12: failed to resolve source metadata for docker.io/library/php:7.1-cli-alpine3.12: docker.io/li...` |
| W0 | f4d-ideatosrl-idephix | 2 | base_image | `ERROR: failed to build: failed to solve: php:7.1-cli-alpine3.12: failed to resolve source metadata for docker.io/library/php:7.1-cli-alpine3.12: docker.io/li...` |
| W0 | f4d-icemic-search-bakery-moe | 2 | lang_deps | `35.59 npm error A complete log of this run can be found in: /root/.npm/_logs/2026-11-28T17_05_19_917Z-debug-0.log` |
| W0 | f4d-ideatosrl-idephix | 3 | base_image | `ERROR: failed to build: failed to solve: php:7.1-cli-alpine3.14: failed to resolve source metadata for docker.io/library/php:7.1-cli-alpine3.14: docker.io/li...` |
| W0 | f4d-jaymoulin-guzzlehttp-cloudflare | 1 | base_image | `ERROR: failed to build: failed to solve: php:7.2.34-alpine3.17: failed to resolve source metadata for docker.io/library/php:7.2.34-alpine3.17: docker.io/libr...` |
| W0 | f4d-icemic-search-bakery-moe | 3 | lang_deps | `14.04 npm error A complete log of this run can be found in: /root/.npm/_logs/2026-11-28T17_06_01_265Z-debug-0.log` |
| W0 | f4d-jaymoulin-guzzlehttp-cloudflare | 3 | base_image | `ERROR: failed to build: failed to solve: php:7.2.34-alpine3.16: failed to resolve source metadata for docker.io/library/php:7.2.34-alpine3.16: docker.io/libr...` |
| W0 | f4d-jeffreyksmithjr-galapagos-nao | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache     build-essential     ca-certificates     curl     git     libblas-dev     liblapack-dev     libopenb...` |
| W0 | f4d-linux-china-mail-catcher | 1 | base_image | `ERROR: failed to build: failed to solve: maven:3.8.8-eclipse-temurin-8-jammy: failed to resolve source metadata for docker.io/library/maven:3.8.8-eclipse-tem...` |
| W0 | f4d-linux-china-mail-catcher | 2 | structure | `ERROR: failed to build: failed to solve: mkdir /usr/src/app: not a directory` |
| W0 | f4d-jeffreyksmithjr-galapagos-nao | 2 | syspkg_other | `step: apt-get update && apt-get install -y --no-install-recommends     ca-certificates     curl     git     build-essential     openssl     libssl-dev     xs...` |
| W0 | f4d-jeffreyksmithjr-galapagos-nao | 3 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-install-recommends     build-essential     git     curl     wget     ca-certificates     libssl-dev     l...` |
| W0 | f4d-minglecm-doc-to-dash | 1 | lang_deps | `step: bundle install` |
| W0 | f4d-mixcore-mix-core | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.36: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:6.0.36: mcr....` |
| W0 | f4d-minglecm-doc-to-dash | 2 | lang_deps | `step: gem install json -v '~> 2.19.9' &&     bundle install` |
| W0 | f4d-ponkotuy-myfleetgirls | 1 | syspkg_other | `0.589 ERROR: unable to select packages:` |
| W0 | f4d-minglecm-doc-to-dash | 3 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-cache         build-essential         libpq-dev         libssl-dev         zlib1g-dev &&     rm -rf /var/...` |
| W0 | f4d-robinmonjo-coincoin | 1 | compile | `step: make release` |
| W0 | f4d-mixcore-mix-core | 2 | compile | `step: dotnet publish Mix.Cms.Web/Mixcore.csproj -c Release --no-self-contained -r linux-x64 -p:PublishTrimmed=false` |
| W0 | f4d-robinmonjo-coincoin | 2 | base_image | `ERROR: failed to build: failed to solve: elixir:1.10-alpine3.12: failed to resolve source metadata for docker.io/library/elixir:1.10-alpine3.12: docker.io/li...` |
| W0 | f4d-mixcore-mix-core | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.36-alpine3.18: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:6...` |
| W0 | f4d-wyhaya-updns | 1 | base_image | `ERROR: failed to build: failed to solve: builder: failed to resolve source metadata for docker.io/library/builder:latest: pull access denied, repository does...` |
| W0 | f4d-wyhaya-updns | 2 | base_image | `#4 ERROR: pull access denied, repository does not exist or may require authorization: server message: insufficient_scope: authorization failed` |
| W0 | f4d-wyhaya-updns | 3 | base_image | `#4 ERROR: pull access denied, repository does not exist or may require authorization: server message: insufficient_scope: authorization failed` |
| W0 | f4d-robinmonjo-coincoin | 3 | compile | `step: make release` |
| W0 | f4d-ronanrodrigo-frisbee | 1 | base_image | `ERROR: failed to build: failed to solve: swift:6.0.3-ubuntu24.04: failed to resolve source metadata for docker.io/library/swift:6.0.3-ubuntu24.04: docker.io/...` |
| W0 | f4d-joseki-jl-joseki-jl | 1 | base_image | `ERROR: failed to build: failed to solve: julia:1.11-bookworm-slim: failed to resolve source metadata for docker.io/library/julia:1.11-bookworm-slim: docker.i...` |
| W0 | f4d-ronanrodrigo-frisbee | 2 | base_image | `ERROR: failed to build: failed to solve: swift:6.0.3-ubuntu24.04: failed to resolve source metadata for docker.io/library/swift:6.0.3-ubuntu24.04: docker.io/...` |
| W0 | f4d-dotenv-linter-dotenv-linter | 1 | compile | `step: cargo build --release  && cargo install --target x86_64-unknown-linux-musl --path dotenv-linter` |
| W0 | f4d-dotenv-linter-dotenv-linter | 2 | compile | `step: cargo build --release  && cargo install --path dotenv-linter  && cargo clean` |
| W0 | f4d-dotenv-linter-dotenv-linter | 3 | base_image | `ERROR: failed to build: failed to solve: messense/rust-musl-cross:x86_64-musl@sha256:8e1017516e173030311111111111111111111111111111111111111111111111: failed...` |
| W0 | f4d-yixiangling-abp-ng-zorro | 1 | base_image | `ERROR: failed to build: failed to solve: nginx:1.27.5-bookworm-slim: failed to resolve source metadata for docker.io/library/nginx:1.27.5-bookworm-slim: dock...` |
| W0 | f4d-edgurgel-httparrot | 1 | unclear | `ERROR: failed to build: failed to solve: docker.io/library/elixir:1.9.4-alpine3.14: not found` |
| W0 | f4d-edgurgel-httparrot | 2 | base_image | `ERROR: failed to build: failed to solve: elixir:1.9.0-alpine3.10: failed to resolve source metadata for docker.io/library/elixir:1.9.0-alpine3.10: docker.io/...` |
| W0 | f4d-yixiangling-abp-ng-zorro | 3 | base_image | `ERROR: failed to build: failed to solve: nginx:1.27.4-slim-bookworm: failed to resolve source metadata for docker.io/library/nginx:1.27.4-slim-bookworm: dock...` |
| W0 | f4d-joseki-jl-joseki-jl | 3 | unclear | `step: julia -e 'using Pkg; Pkg.activate("."); Pkg.instantiate(); Pkg.upgrade("Zlib_jll", "1.3.1+0")'` |
| W0 | f4d-mbraceproject-fspickler | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-install-recommends     git     ca-certificates     && rm -rf /var/lib/apt/lists/*` |
| W0 | f4d-mbraceproject-fspickler | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:3.1-buster-slim: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:3.1...` |
| W0 | f4d-faradayio-cage | 1 | unclear | `step: chown -R rust:rust /src` |
| W0 | f4d-mbraceproject-fspickler | 3 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends         git=1:2.20.1-2+deb10u9         curl=7.64.0-4+deb10u9         ca-certificates &...` |
| W0 | f4d-wassuphq-wassup | 1 | base_image | `ERROR: failed to build: failed to solve: elixir:1.12.4-alpine3.17: failed to resolve source metadata for docker.io/library/elixir:1.12.4-alpine3.17: docker.i...` |
| W0 | f4d-fsprojects-fsharp-formatting | 1 | syspkg_other | `step: apt-get update && apt-get upgrade -y && apt-get clean && rm -rf /var/lib/apt/lists/*` |
| W0 | f4d-wassuphq-wassup | 2 | base_image | `ERROR: failed to build: failed to solve: elixir:1.9.2-alpine3.16: failed to resolve source metadata for docker.io/library/elixir:1.9.2-alpine3.16: docker.io/...` |
| W0 | f4d-fsprojects-fsharp-formatting | 2 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-cache git &&     echo 'echo $GITHUB_TOKEN' > $GIT_ASKPASS &&     chmod +x $GIT_ASKPASS &&     git config ...` |
| W0 | f4d-fsprojects-fsharp-formatting | 3 | unclear | `step: echo 'echo $GITHUB_TOKEN' > $GIT_ASKPASS &&  chmod +x $GIT_ASKPASS &&  chown appuser:appuser $GIT_ASKPASS` |
| W0 | f4d-wassuphq-wassup | 3 | base_image | `ERROR: failed to build: failed to solve: elixir:1.13.4-alpine3.18: failed to resolve source metadata for docker.io/library/elixir:1.13.4-alpine3.18: docker.i...` |
| W0 | f4d-poeticoding-phoenix-chat-example | 1 | base_image | `ERROR: failed to build: failed to solve: elixir:1.7.4-alpine3.18: failed to resolve source metadata for docker.io/library/elixir:1.7.4-alpine3.18: docker.io/...` |
| W0 | f4d-kpcyrd-mini-docker-rust | 2 | unclear | `step: adduser -D -u 10001 appuser && chown -R appuser:appuser /` |
| W0 | f4d-kpcyrd-mini-docker-rust | 3 | base_image | `ERROR: failed to build: failed to solve: rust:1.82.0-alpine3.18: failed to resolve source metadata for docker.io/library/rust:1.82.0-alpine3.18: docker.io/li...` |
| W0 | f4d-poeticoding-phoenix-chat-example | 2 | base_image | `ERROR: failed to build: failed to solve: elixir:1.14.3-alpine3.18: failed to resolve source metadata for docker.io/library/elixir:1.14.3-alpine3.18: docker.i...` |
| W0 | f4d-poeticoding-phoenix-chat-example | 3 | base_image | `ERROR: failed to build: failed to solve: elixir:1.14.3-alpine3.16: failed to resolve source metadata for docker.io/library/elixir:1.14.3-alpine3.16: docker.i...` |
| W0 | f4d-izelnakri-paper-trail | 1 | base_image | `ERROR: failed to build: failed to solve: elixir:1.11.2-alpine3.16: failed to resolve source metadata for docker.io/library/elixir:1.11.2-alpine3.16: docker.i...` |
| W0 | f4d-saltside-thrifter | 1 | lang_deps | `step: bundle install -j $(nproc) --no-cache` |
| W0 | f4d-izelnakri-paper-trail | 2 | base_image | `ERROR: failed to build: failed to solve: elixir:1.11.2-alpine3.16: failed to resolve source metadata for docker.io/library/elixir:1.11.2-alpine3.16: docker.i...` |
| W0 | f4d-saltside-thrifter | 2 | lang_deps | `step: bundle install -j $(nproc) --no-cache` |
| W0 | f4d-izelnakri-paper-trail | 3 | base_image | `ERROR: failed to build: failed to solve: elixir:1.11.2-alpine3.13: failed to resolve source metadata for docker.io/library/elixir:1.11.2-alpine3.13: docker.i...` |
| W0 | f4d-saltside-thrifter | 3 | lang_deps | `step: bundle install -j $(nproc)` |
| W0 | f4d-testlinkopensourcetrms-testlink-code | 2 | base_image | `ERROR: failed to build: failed to solve: pensiero/apache-php-mysql:18.04: failed to resolve source metadata for docker.io/pensiero/apache-php-mysql:18.04: do...` |
| W0 | f4d-testlinkopensourcetrms-testlink-code | 3 | base_image | `ERROR: failed to build: failed to solve: failed to parse stage name "pensiero/apache-php-mysql:1.1.1-1ubuntu2.1~18.04.23": invalid reference format` |
| W0 | f4d-realestate-com-au-akamai-rspec | 2 | lang_deps | `step: bundle install --without development test &&     gem cleanup &&     rm -rf /root/.bundle /root/.gem /usr/local/bundle/cache` |
| W0 | f4d-elixir-waffle-waffle-ecto | 1 | base_image | `ERROR: failed to build: failed to solve: elixir:1.11-alpine3.18: failed to resolve source metadata for docker.io/library/elixir:1.11-alpine3.18: docker.io/li...` |
| W0 | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 1 | missing_tool | `docker build: exit code 1: 0.158 /bin/sh: line 1: microdnf: command not found` |
| W0 | f4d-elixir-waffle-waffle-ecto | 2 | base_image | `ERROR: failed to build: failed to solve: elixir:1.11-alpine3.18: failed to resolve source metadata for docker.io/library/elixir:1.11-alpine3.18: docker.io/li...` |
| W0 | f4d-elixir-waffle-waffle-ecto | 3 | base_image | `ERROR: failed to build: failed to solve: elixir:1.13-alpine3.19: failed to resolve source metadata for docker.io/library/elixir:1.13-alpine3.19: docker.io/li...` |
| W0 | f4d-realestate-com-au-akamai-rspec | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache build-essential` |
| W0 | f4d-matteosister-gitelephant | 1 | base_image | `ERROR: failed to build: failed to solve: php:7.2.34-alpine3.15: failed to resolve source metadata for docker.io/library/php:7.2.34-alpine3.15: docker.io/libr...` |
| W0 | f4d-zyclonite-nassh-relay | 1 | base_image | `ERROR: failed to build: failed to solve: maven:3.9.6-eclipse-temurin-17-jammy: failed to resolve source metadata for docker.io/library/maven:3.9.6-eclipse-te...` |
| W0 | f4d-matteosister-gitelephant | 2 | base_image | `ERROR: failed to build: failed to solve: php:7.2.34-alpine3.14: failed to resolve source metadata for docker.io/library/php:7.2.34-alpine3.14: docker.io/libr...` |
| W0 | f4d-matteosister-gitelephant | 3 | base_image | `ERROR: failed to build: failed to solve: php:7.2.34-alpine3.15: failed to resolve source metadata for docker.io/library/php:7.2.34-alpine3.15: docker.io/libr...` |
| W0 | f4d-ropensci-fishbaseapi | 1 | base_image | `ERROR: failed to build: failed to solve: ruby:2.7.16-bullseye: failed to resolve source metadata for docker.io/library/ruby:2.7.16-bullseye: docker.io/librar...` |
| W0 | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 2 | missing_tool | `docker build: exit code 1: 0.085 /bin/sh: line 1: microdnf: command not found` |
| W0 | f4d-ropensci-fishbaseapi | 2 | base_image | `ERROR: failed to build: failed to solve: ruby:2.7.18-slim: failed to resolve source metadata for docker.io/library/ruby:2.7.18-slim: docker.io/library/ruby:2...` |
| W0 | f4d-ropensci-fishbaseapi | 3 | unclear | `ERROR: failed to build: failed to solve: circular dependency detected on stage: builder` |
| W0 | f4d-kevoree-kevoree | 1 | base_image | `ERROR: failed to build: failed to solve: maven:3.8.1-openjdk-8-alpine3.14: failed to resolve source metadata for docker.io/library/maven:3.8.1-openjdk-8-alpi...` |
| W0 | f4d-kevoree-kevoree | 2 | base_image | `ERROR: failed to build: failed to solve: maven:3.8.1-openjdk-8-alpine3.15: failed to resolve source metadata for docker.io/library/maven:3.8.1-openjdk-8-alpi...` |
| W0 | f4d-kevoree-kevoree | 3 | base_image | `ERROR: failed to build: failed to solve: maven:3.8.1-alpine3.14: failed to resolve source metadata for docker.io/library/maven:3.8.1-alpine3.14: docker.io/li...` |
| W0 | f4d-zyclonite-nassh-relay | 3 | structure | `ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::xhumlqq2c2dsrwtyjjkcw3zi...` |
| W0 | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 3 | missing_tool | `docker build: exit code 1: 0.124 /bin/sh: line 1: microdnf: command not found` |
| W0 | f4d-dejalus-djlu | 1 | syspkg_other | `docker build: exit code 1: 1.046 E: Failed to fetch http://deb.debian.org/debian/dists/stretch-updates/main/binary-amd64/Packages  404  Not Found [IP: 199.23...` |
| W0 | f4d-dejalus-djlu | 2 | base_image | `ERROR: failed to build: failed to solve: php:8.2-slim: failed to resolve source metadata for docker.io/library/php:8.2-slim: docker.io/library/php:8.2-slim: ...` |
| W0 | f4d-zachsaw-binaron-serializer | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.17: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:6.0.17: mcr....` |
| W0 | f4d-dejalus-djlu | 3 | base_image | `ERROR: failed to build: failed to solve: php:8.3-slim: failed to resolve source metadata for docker.io/library/php:8.3-slim: docker.io/library/php:8.3-slim: ...` |
| W0 | f4d-vmware-wavefront-adapter-for-istio | 1 | base_image | `ERROR: failed to build: failed to solve: photon:2.0-20220125: failed to resolve source metadata for docker.io/library/photon:2.0-20220125: docker.io/library/...` |
| W0 | f4d-vmware-wavefront-adapter-for-istio | 2 | base_image | `ERROR: failed to build: failed to solve: photon:2.0-20211110: failed to resolve source metadata for docker.io/library/photon:2.0-20211110: docker.io/library/...` |
| W0 | f4d-vmware-wavefront-adapter-for-istio | 3 | base_image | `ERROR: failed to build: failed to solve: photon:2.0-20190521: failed to resolve source metadata for docker.io/library/photon:2.0-20190521: docker.io/library/...` |
| W0 | f4d-zachsaw-binaron-serializer | 2 | unclear | `step: dotnet test -c Release -v n` |
| W0 | f4d-zachsaw-binaron-serializer | 3 | unclear | `step: dotnet test -c Release -v n` |
| W0 | f4d-codejamninja-easyappointments-docker | 1 | syspkg_pinned | `step: apk add --no-cache         php7=7.0.32-r0         php7-ctype         php7-curl         php7-session         php7-fpm         php7-gd         php7-iconv...` |
| W0 | f4d-tdtds-amazon-auth-proxy | 1 | lang_deps | `step: gem install bundler -v '2.4.22' && bundle install --path=vendor/bundle --without=development:test --jobs=4 --retry=3` |
| W0 | f4d-codejamninja-easyappointments-docker | 2 | syspkg_pinned | `step: apk add --no-cache         php7=7.0.32-r0         php7-common=7.0.32-r0         php7-fpm=7.0.32-r0         php7-ctype=7.0.32-r0         php7-curl=7.0.3...` |
| W0 | f4d-codejamninja-easyappointments-docker | 3 | syspkg_pinned | `step: apk add --no-cache         php7=7.0.32-r0         php7-common=7.0.32-r0         php7-fpm=7.0.32-r0         php7-gd=7.0.32-r0         php7-iconv=7.0.32-...` |
| W0 | f4d-azure-azure-relay-bridge | 1 | structure | `ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::tgpw913utyajqdxvpt1xdsq5...` |
| W0 | f4d-azure-azure-relay-bridge | 2 | base_image | `#4 ERROR: pull access denied, repository does not exist or may require authorization: server message: insufficient_scope: authorization failed` |
| W0 | f4d-azure-azure-relay-bridge | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.36: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:6.0.36: mcr....` |
| W0 | f4d-rnzsgh-eks-workshop-sample-api-service-go | 2 | compile | `step: CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .` |
| W0 | f4d-rnzsgh-eks-workshop-sample-api-service-go | 3 | compile | `step: CGO_ENABLED=0 GOOS=linux go build -o main .` |
| W0 | f4d-skx-markdownshare-com | 1 | syspkg_pinned | `step: apt-get update &&     apt-get install --yes --no-cache --force-yes     redis-server     apache2     libossp-uuid-perl     libjson-perl     libhtml-temp...` |
| W0 | f4d-tdtds-amazon-auth-proxy | 3 | unclear | `step: apt-get update &&     apt-get install -y --no-cache build-essential libyaml-dev libssl-dev &&     mkdir /app &&     cd /app &&     gem install bundler ...` |
| W0 | f4d-skx-markdownshare-com | 2 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-cache --force-yes     redis-server     apache2     libossp-uuid-perl     libjson-perl     libhtml-templat...` |
| W0 | f4d-skx-markdownshare-com | 3 | unclear | `step: git clone https://github.com/skx/markdown.share.git /tmp/markdown.share &&     mkdir -p /srv &&     mv /tmp/markdown.share/* /srv/ &&     rmdir /tmp/ma...` |
| W0 | f4d-pzread-judge | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache     python3     python3-pip     clang     gcc     g++     cmake     libcgroup-dev     git     sudo     ...` |
| W0 | f4d-pzread-judge | 2 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache     python3     python3-pip     clang     gcc     g++     cmake     libcgroup-dev     git     sudo     ...` |
| W0 | f4d-pzread-judge | 3 | unclear | `step: cd judge &&     pip3 install --upgrade     PyYAML==5.4     certifi==2026.10.18     tornado==6.6.1     urllib3==2.8.0     Pygments==2.20.0     Babel==2....` |
| W0 | f4d-stripe-example-terminal-backend | 1 | lang_deps | `step: gem install stringio:3.0.1.1` |
| W0 | f4d-stripe-example-terminal-backend | 2 | lang_deps | `0.936 Could not find gem 'stringio'.` |
| W0 | f4d-unleash-unleash-client-dotnet | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:3.0-buster-slim: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:3.0...` |
| W0 | f4d-unleash-unleash-client-dotnet | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/aspnet:8.0-buster-slim: failed to resolve source metadata for mcr.microsoft.com/dotnet/aspn...` |
| W0 | f4d-stripe-example-terminal-backend | 3 | lang_deps | `step: bundle install` |
| W0 | f4d-volkszaehler-volkszaehler-org | 3 | unclear | `step: apk add --no-cache postgresql-libs     && docker-php-ext-install pcntl pdo_mysql pdo_pgsql mysqli     && apk del postgresql-dev` |
| W0 | f4d-unleash-unleash-client-dotnet | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:8.0-bullseye-slim: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:8...` |
| W0 | f4d-driftphp-skeleton | 1 | base_image | `ERROR: failed to build: failed to solve: driftphp/base-php8:3.15-php8.1-apk: failed to resolve source metadata for docker.io/driftphp/base-php8:3.15-php8.1-a...` |
| W0 | f4d-driftphp-skeleton | 2 | lang_deps | `step: composer install -n --prefer-dist --no-dev --no-suggest &&     composer dump-autoload -n --no-dev --optimize` |
| W0 | f4d-getnelson-slipway | 1 | unclear | `step: ./install-slipway` |
| W0 | f4d-getnelson-slipway | 2 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-cache curl coreutils &&     rm -rf /var/lib/apt/lists/* &&     ln -s /usr/bin/sha1sum /usr/bin/shasum` |
| W0 | f4d-getnelson-slipway | 3 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-cache curl coreutils &&     ln -s /usr/bin/sha1sum /usr/bin/shasum &&     apt-get clean` |
| W0 | f4d-menezes-ssz-feature-express | 3 | lang_deps | `docker build: exit code 1: 1.236 npm error` |
| W0 | f4d-geminabox-geminabox | 1 | lang_deps | `step: bundle install --no-cache` |
| W0 | f4d-geminabox-geminabox | 2 | base_image | `ERROR: failed to build: failed to solve: ruby:3.1.14-slim: failed to resolve source metadata for docker.io/library/ruby:3.1.14-slim: docker.io/library/ruby:3...` |
| W0 | f4d-driftphp-skeleton | 3 | syspkg_other | `step: apk add --no-cache     php     php8     php8-cli     php8-curl     php8-openssl     php8-zlib     php8-libxml     php8-gmp     php8-gnupg     php8-xml ...` |
| W0 | f4d-geminabox-geminabox | 3 | base_image | `ERROR: failed to build: failed to solve: ruby:3.1.3-bookworm: failed to resolve source metadata for docker.io/library/ruby:3.1.3-bookworm: docker.io/library/...` |
| W0 | f4d-c4urself-bump2version | 1 | unclear | `step: git clone https://github.com/pyenv/pyenv.git /.pyenv     && cd /.pyenv     && git checkout v1.2.15` |
| W0 | f4d-senvardarsemih-generic-for-core | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/aspnet:8.0-jammy-slim: failed to resolve source metadata for mcr.microsoft.com/dotnet/aspne...` |
| W0 | f4d-senvardarsemih-generic-for-core | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/core/sdk:3.1-bullseye: failed to resolve source metadata for mcr.microsoft.com/dotnet/core/...` |
| W0 | f4d-c4urself-bump2version | 2 | base_image | `ERROR: failed to build: failed to solve: themattrix/tox-base:ubuntu18.04: failed to resolve source metadata for docker.io/themattrix/tox-base:ubuntu18.04: do...` |
| W0 | f4d-senvardarsemih-generic-for-core | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:8.0-bookworm: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:8.0-bo...` |
| W0 | f4d-thecreazy-chiccocoin | 1 | missing_tool | `docker build: exit code 1: 0.219 /bin/sh: COPY: not found` |
| W0 | f4d-thecreazy-chiccocoin | 2 | missing_tool | `0.106 /bin/sh: COPY: not found` |
| W0 | f4d-thecreazy-chiccocoin | 3 | lang_deps | `docker build: exit code 1: 1.181 npm error Run "npm help ci" for more info` |
| W0 | f4d-c4urself-bump2version | 3 | unclear | `step: curl https://pyenv.run \| bash     && echo 'export PYENV_ROOT="$HOME/.pyenv"' >> ~/.bashrc     && echo 'export PATH="$PYENV_ROOT/bin:$PATH"' >> ~/.bash...` |
| W0 | f4d-lepiaf-sapient-bundle | 1 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     libc-bin=2.28-10+deb10u4     libc-dev-bin=2.28-10+deb10u4     libc6=2.28-10+deb10u4   ...` |
| W0 | f4d-aiursoftweb-tracer | 1 | unclear | `step: groupadd -r app && useradd -r -g app app && chown -R app:app /app` |
| W0 | f4d-gbolo-aws-power-toggle | 3 | missing_tool | `exit code 127: nvm install && make frontend` |
| W0 | f4d-kmlucy-docker-assistant-relay | 2 | lang_deps | `21.16 npm error A complete log of this run can be found in: /root/.npm/_logs/2026-11-28T17_47_04_216Z-debug-0.log` |
| W0 | f4d-errbit-errbit | 1 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| W0 | f4d-errbit-errbit | 2 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| W0 | f4d-errbit-errbit | 3 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| W0 | f4d-chloerei-alipay-demo | 1 | lang_deps | `step: gem install bundler -v "2.4.10" &&     bundle config set --local frozen true &&     bundle install --jobs 4 --retry 3` |
| W0 | f4d-chloerei-alipay-demo | 2 | lang_deps | `step: bundle install --frozen` |
| W0 | f4d-chloerei-alipay-demo | 3 | base_image | `ERROR: failed to build: failed to solve: ruby:2.4-alpine3.19: failed to resolve source metadata for docker.io/library/ruby:2.4-alpine3.19: docker.io/library/...` |
| W0 | f4d-snatch-dev-ntrada | 2 | base_image | `ERROR: failed to build: failed to solve: build: failed to resolve source metadata for docker.io/library/build:latest: pull access denied, repository does not...` |
| W0 | f4d-phpdave11-php-survey-builder | 1 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends     apache2=2.4.67-1~deb11u3     apache2-bin=2.4.67-1~deb11u3     apache2-data=2.4.67-...` |
| W0 | f4d-phpdave11-php-survey-builder | 2 | unclear | `step: apt-get update &&     apt-get install -y --no-install-recommends     sqlite3     libsqlite3-dev     && docker-php-ext-install sqlite3 pdo_sqlite     &&...` |
| W0 | f4d-phpdave11-php-survey-builder | 3 | syspkg_other | `7.014 E: Failed to fetch http://security.debian.org/debian-security/pool/updates/main/c/ca-certificates/ca-certificates_20250419%7edeb12u1%7edeb11u1_all.deb ...` |
| W0 | f4d-steffendx-gonorth | 2 | base_image | `#2 ERROR: pull access denied, repository does not exist or may require authorization: server message: insufficient_scope: authorization failed` |
| W0 | f4d-steffendx-gonorth | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:8.0.14: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:8.0.14: mcr....` |
| W0 | f4d-gigas002-gtiff2tiles | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.361: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:6.0.361: mc...` |
| W0 | f4d-serebrov-emoji-mart-vue | 1 | syspkg_other | `4.571 E: Unable to locate package codecov` |
| W0 | f4d-hanhan1978-docker-laravel54-skelton | 1 | unclear | `step: apk upgrade --update     && apk add --no-cache        zlib-dev        nginx     && docker-php-ext-install pdo_mysql zip     && mkdir -p /run/nginx` |
| W0 | f4d-hanhan1978-docker-laravel54-skelton | 2 | unclear | `step: apk add --no-cache     zlib-dev     libzip-dev     nginx     && docker-php-ext-install pdo_mysql zip     && mkdir /run/nginx` |
| W0 | f4d-hanhan1978-docker-laravel54-skelton | 3 | base_image | `ERROR: failed to build: failed to solve: php:7.1-fpm-alpine3.20: failed to resolve source metadata for docker.io/library/php:7.1-fpm-alpine3.20: docker.io/li...` |
| W0 | f4d-nanotools-nanonodemonitor | 1 | base_image | `ERROR: failed to build: failed to solve: php:8.0-apache-bullseye-slim: failed to resolve source metadata for docker.io/library/php:8.0-apache-bullseye-slim: ...` |
| W0 | f4d-rob3139-parse-server-example | 1 | unclear | `step: useradd -r -u 1001 -g node nodejs && chown -R nodejs:nodejs /parse` |
| W0 | f4d-nanotools-nanonodemonitor | 2 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     rm -rf /var/lib/apt/lists/* &&     rm /var/www/html/Dockerfile /var/www/html/en...` |
| W0 | f4d-rob3139-parse-server-example | 2 | lang_deps | `step: mkdir -p /parse && cd /parse && npm install --no-cache` |
| W0 | f4d-nazar-pc-docker-phpmyadmin | 1 | unclear | `step: PHPMYADMIN_VERSION=5.0.2 &&  apt-get update &&  apt-get install -y --no-install-recommends   linux-libc-dev=5.10.262-1   apache2=2.4.67-1~deb11u3   apa...` |
| W0 | f4d-nazar-pc-docker-phpmyadmin | 2 | syspkg_other | `step: apt-get update &&  apt-get dist-upgrade -y &&  apt-get clean &&  rm -rf /var/lib/apt/lists/*` |
| W0 | f4d-dmstr-docker-yii2-app | 1 | lang_deps | `step: a2enmod rewrite &&     composer install --prefer-dist --optimize-autoloader --no-dev &&     composer clear-cache` |
| W0 | f4d-dev-sec-example-puppet-hardening | 1 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-cache puppet &&     rm -rf /var/lib/apt/lists/*` |
| W0 | f4d-dev-sec-example-puppet-hardening | 2 | base_image | `ERROR: failed to build: failed to solve: ubuntu:trusty-updates: failed to resolve source metadata for docker.io/library/ubuntu:trusty-updates: docker.io/libr...` |
| W0 | f4d-dmstr-docker-yii2-app | 2 | lang_deps | `step: composer install --prefer-dist --optimize-autoloader --no-dev &&     composer clear-cache` |
| W0 | f4d-nabeelio-phpvms | 2 | missing_tool | `#18 0.164 /bin/sh: useradd: not found` |
| W0 | f4d-dmstr-docker-yii2-app | 3 | missing_tool | `exit code 127: a2enmod rewrite &&     WORKDIR /app &&     composer install --prefer-dist --optimize-autoloader --no-dev &&     composer clear-cache` |
| W0 | f4d-l3m0n-ctf-tools | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache git virtualenvwrapper && rm -rf /var/lib/apt/lists/*` |
| W0 | f4d-l3m0n-ctf-tools | 2 | unclear | `step: adduser ctf &&     chown -R ctf.ctf /home/ctf/tools` |
| W0 | f4d-l3m0n-ctf-tools | 3 | missing_tool | `exit code 127: adduser ctf &&     apt-get update &&     apt-get install -y --no-cache git virtualenvwrapper &&     rm -rf /var/lib/apt/lists/*` |
| W0 | f4d-docker-hub-frolvlad-docker-alpine-python3 | 1 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 &&     if [ ! -e /usr/bin/python ]; then ln -sf python3 /usr/bin/python ; fi &&      ...` |
| W0 | f4d-docker-hub-frolvlad-docker-alpine-python3 | 3 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 libcrypto3=3.0.19-r0 libssl3=3.0.19-r0 &&     if [ ! -e /usr/bin/python ]; then ln -s...` |
| W0 | f4d-kieranajp-k8s-php-fpm | 1 | base_image | `ERROR: failed to build: failed to solve: php:7.2-fpm-alpine3.16: failed to resolve source metadata for docker.io/library/php:7.2-fpm-alpine3.16: docker.io/li...` |
| W0 | f4d-kieranajp-k8s-php-fpm | 2 | base_image | `ERROR: failed to build: failed to solve: php:7.2-fpm-alpine3.15: failed to resolve source metadata for docker.io/library/php:7.2-fpm-alpine3.15: docker.io/li...` |
| W0 | f4d-fortrabbit-phpco-docker | 2 | base_image | `ERROR: failed to build: failed to solve: php:7.4-cli-alpine3.18: failed to resolve source metadata for docker.io/library/php:7.4-cli-alpine3.18: docker.io/li...` |
| W0 | f4d-fortrabbit-phpco-docker | 3 | base_image | `ERROR: failed to build: failed to solve: php:7.4-cli-alpine3.19: failed to resolve source metadata for docker.io/library/php:7.4-cli-alpine3.19: docker.io/li...` |
| W0 | f4d-xaljer-docker-kodexplorer | 1 | base_image | `ERROR: failed to build: failed to solve: php:7.3-alpine3.19: failed to resolve source metadata for docker.io/library/php:7.3-alpine3.19: docker.io/library/ph...` |
| W0 | f4d-xaljer-docker-kodexplorer | 2 | unclear | `step: set -x   && apk add --no-cache --update         freetype libpng libjpeg-turbo         freetype-dev libpng-dev libjpeg-turbo-dev   && docker-php-ext-con...` |
| W0 | f4d-xaljer-docker-kodexplorer | 3 | unclear | `step: set -x   && apk --no-cache add         freetype libpng libjpeg-turbo         freetype-dev libpng-dev libjpeg-turbo-dev   && docker-php-ext-configure gd...` |
| W0 | f4d-dwimberger-ldap-ad-it | 1 | base_image | `ERROR: failed to build: failed to solve: openjdk:8u392-jre-alpine: failed to resolve source metadata for docker.io/library/openjdk:8u392-jre-alpine: docker.i...` |
| W0 | f4d-dwimberger-ldap-ad-it | 2 | base_image | `ERROR: failed to build: failed to solve: openjdk:8u402-jre-alpine: failed to resolve source metadata for docker.io/library/openjdk:8u402-jre-alpine: docker.i...` |
| W0 | f4d-headmelted-archie | 1 | syspkg_pinned | `1.131 E: Failed to fetch http://security.debian.org/debian-security/dists/stretch/updates/main/binary-amd64/Packages  404  Not Found [IP: 151.101.66.132 80]` |
| W0 | f4d-headmelted-archie | 2 | syspkg_pinned | `docker build: exit code 1: 1.375 E: Failed to fetch http://deb.debian.org/debian/dists/stretch/main/binary-amd64/Packages  404  Not Found [IP: 199.232.82.132...` |
| W0 | f4d-headmelted-archie | 3 | base_image | `ERROR: failed to build: failed to solve: failed to parse stage name "debian:stretch-slim:20240122s0": invalid reference format` |
| W0 | f4d-idoop-docker-apollo | 1 | base_image | `ERROR: failed to build: failed to solve: maven:3.8.1-openjdk-8-alpine: failed to resolve source metadata for docker.io/library/maven:3.8.1-openjdk-8-alpine: ...` |
| W0 | f4d-idoop-docker-apollo | 2 | base_image | `ERROR: failed to build: failed to solve: maven:3.8.1-jdk-8-alpine3.12: failed to resolve source metadata for docker.io/library/maven:3.8.1-jdk-8-alpine3.12: ...` |
| W0 | f4d-idoop-docker-apollo | 3 | base_image | `ERROR: failed to build: failed to solve: maven:3.8-alpine: failed to resolve source metadata for docker.io/library/maven:3.8-alpine: docker.io/library/maven:...` |
| W0 | f4d-vgaidarji-android-github-actions-build | 3 | base_image | `ERROR: failed to build: failed to solve: vgaidarji/docker-android-build:v1.0.2: failed to resolve source metadata for docker.io/vgaidarji/docker-android-buil...` |
| W0 | f4d-bump-sh-github-action | 1 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     imagemagick=8:6.9.11.60+dfsg-1.3+deb11u16     curl=7.74.0-1.3+deb11u16     git=1:2.30....` |
| W0 | f4d-rnzsgh-eks-workshop-sample-api-service-go | 1 | compile | `step: CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .` |
| W0 | f4d-pamendoz-personaldockercompose | 2 | base_image | `ERROR: failed to build: failed to solve: nextcloud:trixie: failed to resolve source metadata for docker.io/library/nextcloud:trixie: docker.io/library/nextcl...` |
| W0 | f4d-pamendoz-personaldockercompose | 3 | syspkg_other | `step: apt update && apt install -y --no-cache     supervisor nano   && rm -rf /var/lib/apt/lists/*   && mkdir /var/log/supervisord /var/run/supervisord` |
| W0+W1+W2-EOL | demo-django | 1 | lang_deps | `5.137 ERROR: ResolutionImpossible: for help visit https://pip.pypa.io/en/latest/topics/dependency-resolution/#dealing-with-dependency-conflicts` |
| W0+W1+W2-EOL | demo-express-backend | 2 | lang_deps | `20.15 npm error [--include <prod\|dev\|optional\|peer> [--include <prod\|dev\|optional\|peer> ...]]` |
| W0+W1+W2-EOL | demo-fastapi | 2 | lang_deps | `docker build: exit code 1: #11 8.361 ERROR: No matching distribution found for pip==26.2.0` |
| W0+W1+W2-EOL | demo-golang-backend | 2 | missing_tool | `exit code 127: apk add --no-cache git &&     --mount=type=cache,target=/go/pkg/mod/cache     go mod download` |
| W0+W1+W2-EOL | demo-golang-backend | 3 | lang_deps | `step: go get github.com/go-chi/chi/v5@5.4.0 &&     go mod download` |
| W0+W1+W2-EOL | d3-glimesh-broadcast-box | 1 | structure | `ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::v55atfu8nixxq1x2remqbpyw...` |
| W0+W1+W2-EOL | d3-glimesh-broadcast-box | 2 | unclear | `ERROR: failed to build: failed to solve: lstat /broadcast-box/web/build: no such file or directory` |
| W0+W1+W2-EOL | d3-jfryy-qq | 1 | unclear | `step: go get golang.org/x/net@v0.62.0 golang.org/x/text@v0.41.0 golang.org/x/sys@v0.44.0 && go mod tidy && go build -o bin/qq -ldflags="-linkmode external -e...` |
| W0+W1+W2-EOL | d3-jfryy-qq | 2 | base_image | `ERROR: failed to build: failed to solve: golang:1.27-bullseye: failed to resolve source metadata for docker.io/library/golang:1.27-bullseye: docker.io/librar...` |
| W0+W1+W2-EOL | d3-jfryy-qq | 3 | lang_deps | `step: go get golang.org/x/net@v0.62.0 golang.org/x/text@v0.41.0 golang.org/x/sys@v0.44.0 && go mod tidy` |
| W0+W1+W2-EOL | d3-tracecathq-tracecat-prod | 1 | syspkg_pinned | `step: apk add --no-cache libc6-compat libcrypto3=3.5.9-r1 libssl3=3.5.9-r1 zlib=1.4-r0` |
| W0+W1+W2-EOL | d3-raywangqvq-bilibilitoolpro | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:8.0.110: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:8.0.110: mc...` |
| W0+W1+W2-EOL | d3-astrbotdevs-astrbot | 2 | lang_deps | `step: uv pip install -r requirements.txt --no-cache-dir --system pillow==13.0.0 mcp==2.2.0 soupsieve==4.0.0 filelock==4.2.1 jaraco.context==6.1.0 wheel==0.46.2` |
| W0+W1+W2-EOL | d3-tracecathq-tracecat-prod | 2 | compile | `81.66 src/components/tags-input.tsx(19,6): error TS2739: Type '{ activeTagIndex: number \| null; setActiveTagIndex: Dispatch<SetStateAction<number \| null>>;...` |
| W0+W1+W2-EOL | d3-astrbotdevs-astrbot | 3 | lang_deps | `step: uv pip install socksio uv pyffmpeg pilk --no-cache-dir --system` |
| W0+W1+W2-EOL | d3-badtuxx-girus-cli | 2 | lang_deps | `step: go get golang.org/x/net@v0.62.0 golang.org/x/text@v0.41.0 go.opentelemetry.io/otel/trace@v1.47.0 golang.org/x/sys@v0.44.0 && go mod tidy` |
| W0+W1+W2-EOL | d3-badtuxx-girus-cli | 3 | syspkg_other | `docker build: exit code 1: 3.795 ERROR: unable to select packages:` |
| W0+W1+W2-EOL | d3-bruin-data-bruin | 1 | missing_tool | `exit code 127: apt-get update && apt-get install -y --no-install-recommends curl git &&     adduser --disabled-password --gecos '' bruin &&     apt-get clean...` |
| W0+W1+W2-EOL | d3-bruin-data-bruin | 2 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache curl git && rm -rf /var/lib/apt/lists/*` |
| W0+W1+W2-EOL | d3-bruin-data-bruin | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache curl git && rm -rf /var/lib/apt/lists/*` |
| W0+W1+W2-EOL | d3-tracecathq-tracecat-prod | 3 | unclear | `build took longer than 10m0s` |
| W0+W1+W2-EOL | d3-datawhores-of-scraper | 1 | base_image | `ERROR: failed to build: failed to solve: ghcr.io/astral-sh/uv:2024.05.27-python3.11-bookworm-slim: failed to resolve source metadata for ghcr.io/astral-sh/uv...` |
| W0+W1+W2-EOL | d3-datawhores-of-scraper | 3 | missing_tool | `exit code 127: uv venv` |
| W0+W1+W2-EOL | d3-lanyi1998-dnslog-go | 1 | unclear | `step: go get golang.org/x/net@v0.62.0 gopkg.in/yaml.v3@v3.0.1 &&     go mod tidy &&     GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-w...` |
| W0+W1+W2-EOL | d3-marcopiovanello-yt-dlp-web-ui | 1 | unclear | `step: apk add --no-cache ffmpeg ca-certificates &&     apk del .apk-deps &&     pip install --no-cache-dir "yt-dlp[default,curl-cffi,mutagen,pycryptodomex,ph...` |
| W0+W1+W2-EOL | d3-lanyi1998-dnslog-go | 3 | unclear | `step: go get golang.org/x/net@v0.62.0 && go get gopkg.in/yaml.v3@v3.0.1 && go mod tidy && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="...` |
| W0+W1+W2-EOL | f4d-18f-content-guide | 1 | unclear | `ERROR: failed to build: failed to solve: process "/bin/sh -c bundle install" did not complete successfully: unable to find user jekyll: no matching entries i...` |
| W0+W1+W2-EOL | d3-vogler-free-games-claimer | 1 | unclear | `step: apt-get update     && apt-get install --no-install-recommends -y curl ca-certificates gnupg     && mkdir -p /etc/apt/keyrings     && curl -fsSL https:/...` |
| W0+W1+W2-EOL | f4d-18f-content-guide | 2 | unclear | `step: apt-get update &&     apt-get install -y --no-install-recommends build-essential libyaml-dev zlib1g-dev &&     rm -rf /var/lib/apt/lists/* &&     gem i...` |
| W0+W1+W2-EOL | d3-vogler-free-games-claimer | 2 | unclear | `step: apt-get update     && apt-get install --no-install-recommends -y curl ca-certificates gnupg     && mkdir -p /etc/apt/keyrings     && curl -fsSL https:/...` |
| W0+W1+W2-EOL | d3-unitycatalog-unitycatalog | 1 | unclear | `build took longer than 10m0s` |
| W0+W1+W2-EOL | d3-vogler-free-games-claimer | 3 | syspkg_other | `step: apt-get update     && apt-get install --no-install-recommends -y curl ca-certificates gnupg     && mkdir -p /etc/apt/keyrings     && curl -fsSL https:/...` |
| W0+W1+W2-EOL | f4d-3scale-3scale-toolbox | 1 | lang_deps | `step: bundle install     && bundle binstubs 3scale_toolbox` |
| W0+W1+W2-EOL | f4d-3scale-3scale-toolbox | 2 | lang_deps | `step: bundle config --local silence_root_warning 1     && bundle config --local disable_shared_gems 1     && bundle config --local without "development test"...` |
| W0+W1+W2-EOL | f4d-18f-content-guide | 3 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     imagemagick=8:6.9.11.60+dfsg-1.3+deb11u16     linux-libc-dev=5.10.262-1     libaom0=1....` |
| W0+W1+W2-EOL | f4d-alexr1712-messenger-to-telegram | 1 | lang_deps | `docker build: exit code 1: 5.318 npm error` |
| W0+W1+W2-EOL | f4d-appwish-graphqlapi | 1 | unclear | `ERROR: failed to build: failed to solve: circular dependency detected on stage: builder` |
| W0+W1+W2-EOL | f4d-appwish-graphqlapi | 2 | syspkg_pinned | `docker build: exit code 1: 2.054 ERROR: unable to select packages:` |
| W0+W1+W2-EOL | f4d-appwish-graphqlapi | 3 | unclear | `step: groupadd --system --gid 1001 appuser && useradd --system --uid 1001 --gid appuser appuser && chown -R appuser:appuser /usr/app` |
| W0+W1+W2-EOL | f4d-ardalis-specification | 1 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends --only-upgrade     libperl5.32=5.32.1-4+deb11u5     perl=5.32.1-4+deb11u5     perl-bas...` |
| W0+W1+W2-EOL | f4d-atifaziz-linqpadless | 1 | compile | `step: dotnet pack -c Release src` |
| W0+W1+W2-EOL | d3-unitycatalog-unitycatalog | 3 | unclear | `build took longer than 10m0s` |
| W0+W1+W2-EOL | f4d-atifaziz-linqpadless | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.426-alpine3.16: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:...` |
| W0+W1+W2-EOL | f4d-atomheartother-wanwan-html5 | 1 | unclear | `step: addgroup -g 1001 -S appgroup && adduser -S nginx -u 1001 -G appgroup` |
| W0+W1+W2-EOL | f4d-atifaziz-linqpadless | 3 | compile | `step: dotnet pack -c Release src` |
| W0+W1+W2-EOL | f4d-bizanc-bizanc-io-core | 1 | unclear | `step: dotnet restore Bizanc.io.Matching.sln` |
| W0+W1+W2-EOL | f4d-code4sac-codeforsacramento-org | 1 | lang_deps | `step: bundle update nokogiri kramdown commonmarker bundler concurrent-ruby rubyzip activesupport stringio webrick ffi json addressable && bundle install` |
| W0+W1+W2-EOL | f4d-centerforopenscience-cas-overlay | 1 | compile | `step: mvn clean package -P nocheck` |
| W0+W1+W2-EOL | f4d-centerforopenscience-cas-overlay | 2 | compile | `step: mvn clean package -P nocheck` |
| W0+W1+W2-EOL | f4d-couchrest-couchrest-model | 1 | lang_deps | `docker build: exit code 1: 22.37 ERROR:  Error installing bundler:` |
| W0+W1+W2-EOL | f4d-couchrest-couchrest-model | 3 | lang_deps | `step: bundle install --jobs=3 --retry=3 &&     rm -rf /var/lib/apt/lists/* &&     bundle cache --no-bin` |
| W0+W1+W2-EOL | f4d-centerforopenscience-cas-overlay | 3 | compile | `step: mvn clean package -P nocheck` |
| W0+W1+W2-EOL | f4d-code4sac-codeforsacramento-org | 3 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     libexpat1=2.2.6-2+deb10u7     libc6=2.28-10+deb10u4     libssl1.1=1.1.1n-0+deb10u6    ...` |
| W0+W1+W2-EOL | f4d-eiriktsarpalis-typeshape | 1 | unclear | `ERROR: failed to build: failed to solve: process "/bin/sh -c echo 'echo $GITHUB_TOKEN' > $GIT_ASKPASS && \tchmod +x $GIT_ASKPASS" did not complete successful...` |
| W0+W1+W2-EOL | f4d-digimarc-corp-whalerator | 1 | lang_deps | `docker build: exit code 1: 12.07 npm error /root/.npm/_logs/2026-11-28T21_26_24_972Z-eresolve-report.txt` |
| W0+W1+W2-EOL | f4d-digimarc-corp-whalerator | 2 | lang_deps | `docker build: exit code 1: 150.3 npm error /root/.npm/_logs/2026-11-28T21_29_33_941Z-eresolve-report.txt` |
| W0+W1+W2-EOL | f4d-ety001-online-clipboard | 1 | base_image | `ERROR: failed to build: failed to solve: ety001/swoole:alpine: failed to resolve source metadata for docker.io/ety001/swoole:alpine: docker.io/ety001/swoole:...` |
| W0+W1+W2-EOL | f4d-digimarc-corp-whalerator | 3 | lang_deps | `docker build: exit code 1: 144.7 npm error /root/.npm/_logs/2026-11-28T21_32_16_626Z-eresolve-report.txt` |
| W0+W1+W2-EOL | f4d-dsibilio-rsocket-demo | 2 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache curl && rm -rf /var/lib/apt/lists/*` |
| W0+W1+W2-EOL | f4d-flix-tech-avro-serde-php | 1 | unclear | `step: apk add --no-cache --virtual .build-deps $PHPIZE_DEPS     && apk add --no-cache --virtual .runtime-deps git libzip-dev     && docker-php-source extract...` |
| W0+W1+W2-EOL | f4d-ety001-online-clipboard | 3 | missing_tool | `exit code 127: cd /app && git clone https://github.com/ety001/online-clipboard.git &&     cd online-clipboard &&     git fetch origin fe &&     git checkout ...` |
| W0+W1+W2-EOL | f4d-flores-moarcats-app | 1 | lang_deps | `step: gem install -v 2.4.22 bundler && bundle install` |
| W0+W1+W2-EOL | f4d-flores-moarcats-app | 2 | lang_deps | `step: gem install -v 2.2.33 bundler && bundle install` |
| W0+W1+W2-EOL | f4d-flix-tech-avro-serde-php | 3 | unclear | `step: apk add --no-cache --virtual .build-deps $PHPIZE_DEPS     && apk add --no-cache --virtual .runtime-deps git libzip-dev     && docker-php-source extract...` |
| W0+W1+W2-EOL | f4d-flores-moarcats-app | 3 | lang_deps | `docker build: exit code 1: 8.089 Unfortunately, an unexpected error occurred, and Bundler cannot continue.` |
| W0+W1+W2-EOL | f4d-hmbsbige-bilibilimangaautoclockin | 1 | unclear | `step: chown -R appuser:appgroup /app` |
| W0+W1+W2-EOL | f4d-hmbsbige-bilibilimangaautoclockin | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/core/runtime:3.1-buster-slim-20220808: failed to resolve source metadata for mcr.microsoft....` |
| W0+W1+W2-EOL | f4d-icemic-search-bakery-moe | 1 | lang_deps | `docker build: exit code 1: 56.44 npm ERR! Failed at the nodejieba@2.4.1 install script.` |
| W0+W1+W2-EOL | f4d-ideatosrl-idephix | 1 | syspkg_pinned | `step: apk add --no-cache apk-tools=2.10.7-r0` |
| W0+W1+W2-EOL | f4d-ideatosrl-idephix | 2 | syspkg_pinned | `step: apk add --no-cache     apk-tools=2.10.7-r0     curl=7.66.0-r4     libcurl=7.66.0-r4     libcrypto1.1=1.1.1k-r0     libssl1.1=1.1.1k-r0     openssl=1.1....` |
| W0+W1+W2-EOL | f4d-icemic-search-bakery-moe | 2 | lang_deps | `docker build: exit code 1: 79.19 npm ERR! Failed at the nodejieba@2.4.1 install script.` |
| W0+W1+W2-EOL | f4d-icemic-search-bakery-moe | 3 | unclear | `ERROR: failed to build: failed to solve: circular dependency detected on stage: stage-0` |
| W0+W1+W2-EOL | f4d-jeffreyksmithjr-galapagos-nao | 1 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-cache     build-essential     ca-certificates=20200601~deb9u2     curl=7.52.1-5+deb9u16     git=1:2.11.0-3+de...` |
| W0+W1+W2-EOL | f4d-minglecm-doc-to-dash | 1 | unclear | `step: chown -R rubyuser:rubyuser /gem` |
| W0+W1+W2-EOL | f4d-jeffreyksmithjr-galapagos-nao | 2 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     build-essential=12.2.0-14+deb9u1     git=1:2.11.0-3+deb9u7     curl=7.52.1-5+deb9u16  ...` |
| W0+W1+W2-EOL | f4d-linux-china-mail-catcher | 2 | base_image | `ERROR: failed to build: failed to solve: gcr.io/distroless/java11:11.0.21: failed to resolve source metadata for gcr.io/distroless/java11:11.0.21: gcr.io/dis...` |
| W0+W1+W2-EOL | f4d-jeffreyksmithjr-galapagos-nao | 3 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends     build-essential=12.1ubuntu1     git=1:2.30.1-1ubuntu1.9     curl=7.68.0-1ubuntu2.7...` |
| W0+W1+W2-EOL | f4d-ponkotuy-myfleetgirls | 1 | syspkg_other | `step: apk add --no-cache openjdk8-jdk-headless curl` |
| W0+W1+W2-EOL | f4d-robinmonjo-coincoin | 1 | compile | `step: make release` |
| W0+W1+W2-EOL | f4d-robinmonjo-coincoin | 2 | compile | `step: make release` |
| W0+W1+W2-EOL | f4d-robinmonjo-coincoin | 3 | compile | `step: make release` |
| W0+W1+W2-EOL | f4d-wyhaya-updns | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache build-essential curl && curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs \| sh -s -- -y && . "...` |
| W0+W1+W2-EOL | f4d-mixcore-mix-core | 2 | unclear | `build took longer than 10m0s` |
| W0+W1+W2-EOL | f4d-dotenv-linter-dotenv-linter | 1 | lang_deps | `step: cargo fetch` |
| W0+W1+W2-EOL | f4d-dotenv-linter-dotenv-linter | 2 | compile | `step: cargo build --release --target x86_64-unknown-linux-musl` |
| W0+W1+W2-EOL | f4d-yixiangling-abp-ng-zorro | 1 | unclear | `step: useradd --create-home --shell /usr/sbin/nologin nginx &&     chown -R nginx:nginx /usr/share/nginx/html` |
| W0+W1+W2-EOL | f4d-mbraceproject-fspickler | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-install-recommends     git     ca-certificates     && rm -rf /var/lib/apt/lists/*` |
| W0+W1+W2-EOL | f4d-mbraceproject-fspickler | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache     git     curl     ca-certificates     && rm -rf /var/lib/apt/lists/*` |
| W0+W1+W2-EOL | f4d-wassuphq-wassup | 1 | base_image | `ERROR: failed to build: failed to solve: elixir:1.17-alpine3.21: failed to resolve source metadata for docker.io/library/elixir:1.17-alpine3.21: docker.io/li...` |
| W0+W1+W2-EOL | f4d-fsprojects-fsharp-formatting | 1 | syspkg_other | `step: apt-get update && apt-get upgrade -y && apt-get clean && rm -rf /var/lib/apt/lists/*` |
| W0+W1+W2-EOL | f4d-poeticoding-phoenix-chat-example | 1 | lang_deps | `step: mix deps.compile &&     mix do compile, phx.digest` |
| W0+W1+W2-EOL | f4d-poeticoding-phoenix-chat-example | 2 | unclear | `step: mix do deps.compile, compile, phx.digest` |
| W0+W1+W2-EOL | f4d-poeticoding-phoenix-chat-example | 3 | lang_deps | `step: mix deps.get &&     mix deps.unlock phoenix phoenix_html &&     mix deps.get phoenix@1.8.9 phoenix_html@3.0.4 &&     mix deps.compile` |
| W0+W1+W2-EOL | f4d-kpcyrd-mini-docker-rust | 3 | base_image | `#2 ERROR: pull access denied, repository does not exist or may require authorization: server message: insufficient_scope: authorization failed` |
| W0+W1+W2-EOL | f4d-izelnakri-paper-trail | 1 | unclear | `step: apk add --no-cache git &&     echo "y" \| mix local.hex --force &&     echo "y" \| mix local.rebar --force &&     apk del git` |
| W0+W1+W2-EOL | f4d-izelnakri-paper-trail | 2 | lang_deps | `step: echo "y" \| mix local.hex --if-missing && echo "y" \| mix local.rebar --if-missing &&   mix deps.get &&   MIX_ENV=test mix deps.compile &&   MIX_ENV=$M...` |
| W0+W1+W2-EOL | f4d-saltside-thrifter | 1 | lang_deps | `step: bundle install -j $(nproc)` |
| W0+W1+W2-EOL | f4d-izelnakri-paper-trail | 3 | lang_deps | `step: mix deps.get && MIX_ENV=test mix deps.compile &&   MIX_ENV=$MIX_ENV mix deps.compile` |
| W0+W1+W2-EOL | f4d-saltside-thrifter | 2 | lang_deps | `step: bundle install -j $(nproc) --quiet` |
| W0+W1+W2-EOL | f4d-saltside-thrifter | 3 | lang_deps | `step: bundle install -j $(nproc)` |
| W0+W1+W2-EOL | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 1 | missing_tool | `docker build: exit code 1: 0.576 /bin/sh: line 1: microdnf: command not found` |
| W0+W1+W2-EOL | f4d-realestate-com-au-akamai-rspec | 1 | unclear | `step: apt-get update &&     apt-get install -y --no-install-recommends     build-essential     libpq-dev     libmysqlclient-dev     libsqlite3-dev     && bun...` |
| W0+W1+W2-EOL | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 2 | missing_tool | `docker build: exit code 1: 0.333 /bin/sh: line 1: microdnf: command not found` |
| W0+W1+W2-EOL | f4d-realestate-com-au-akamai-rspec | 2 | lang_deps | `step: gem install bundler -v 2.2.33 && bundle _2.2.33_ install --jobs 4 --retry 3` |
| W0+W1+W2-EOL | f4d-realestate-com-au-akamai-rspec | 3 | unclear | `step: apt-get update && apt-get install -y --no-install-recommends bundler &&     gem install bundler -v ">= 2.2.33" &&     rm -rf /var/lib/apt/lists/*` |
| W0+W1+W2-EOL | f4d-elixir-waffle-waffle-ecto | 1 | lang_deps | `step: mix deps.get && mix deps.compile` |
| W0+W1+W2-EOL | f4d-elixir-waffle-waffle-ecto | 2 | lang_deps | `step: mix deps.get && mix deps.compile` |
| W0+W1+W2-EOL | f4d-elixir-waffle-waffle-ecto | 3 | lang_deps | `step: mix deps.get && mix deps.compile` |
| W0+W1+W2-EOL | f4d-testlinkopensourcetrms-testlink-code | 2 | base_image | `ERROR: failed to build: failed to solve: pensiero/apache-php-mysql:18.04: failed to resolve source metadata for docker.io/pensiero/apache-php-mysql:18.04: do...` |
| W0+W1+W2-EOL | f4d-testlinkopensourcetrms-testlink-code | 3 | syspkg_other | `docker build: exit code 1: 16.47 E: Failed to fetch http://ppa.launchpad.net/ondrej/php/ubuntu/pool/main/o/openssl/libssl1.1_1.1.1g-1+ubuntu18.04.1+deb.sury....` |
| W0+W1+W2-EOL | f4d-matteosister-gitelephant | 1 | unclear | `step: apk update     && apk add --no-cache --virtual .build-deps zlib-dev     && docker-php-ext-install zip     && php -r "readfile('https://getcomposer.org/...` |
| W0+W1+W2-EOL | f4d-matteosister-gitelephant | 2 | compile | `step: php -r "readfile('https://getcomposer.org/installer');" > composer-setup.php     && php composer-setup.php     && php -r "unlink('composer-setup.php');...` |
| W0+W1+W2-EOL | f4d-ropensci-fishbaseapi | 1 | lang_deps | `step: cd /opt/sinatra &&     gem update --system &&     bundle update rack activesupport sinatra rack-protection concurrent-ruby stringio rexml bundler webri...` |
| W0+W1+W2-EOL | f4d-ropensci-fishbaseapi | 2 | syspkg_other | `step: apt-get update && apt-get upgrade -y && rm -rf /var/lib/apt/lists/*` |
| W0+W1+W2-EOL | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 3 | unclear | `build took longer than 10m0s` |
| W0+W1+W2-EOL | f4d-kevoree-kevoree | 3 | missing_tool | `11.61 /bin/sh: COPY: not found` |
| W0+W1+W2-EOL | f4d-dejalus-djlu | 1 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     linux-libc-dev=4.9.320-2     libssh2-1=1.7.0-1+deb9u2     curl=7.52.1-5+deb9u16     li...` |
| W0+W1+W2-EOL | f4d-troessner-reek | 1 | lang_deps | `step: gem install bundler -v '>= 2.2.33'` |
| W0+W1+W2-EOL | f4d-ropensci-fishbaseapi | 3 | syspkg_pinned | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     apt-get install -y --no-install-recommends         libmariadb3=1:10.3.39-0+deb1...` |
| W0+W1+W2-EOL | f4d-zachsaw-binaron-serializer | 1 | unclear | `step: dotnet test -c Release -v n` |
| W0+W1+W2-EOL | f4d-vmware-wavefront-adapter-for-istio | 1 | unclear | `step: tdnf --refresh --no-cache install -y wget tar gzip git &&     wget -P /tmp -q https://dl.google.com/go/go1.12.1.linux-amd64.tar.gz &&     tar -C /usr/l...` |
| W0+W1+W2-EOL | f4d-vmware-wavefront-adapter-for-istio | 2 | base_image | `ERROR: failed to build: failed to solve: photon:2.0-20210916: failed to resolve source metadata for docker.io/library/photon:2.0-20210916: docker.io/library/...` |
| W0+W1+W2-EOL | f4d-zachsaw-binaron-serializer | 2 | unclear | `step: dotnet test -c Release -v n` |
| W0+W1+W2-EOL | f4d-troessner-reek | 2 | lang_deps | `step: gem install bundler -v ">= 2.2.33" && bundle install --without debugging development` |
| W0+W1+W2-EOL | f4d-zachsaw-binaron-serializer | 3 | unclear | `step: dotnet test -c Release -v n` |
| W0+W1+W2-EOL | f4d-cumulusrdf-cumulusrdf | 1 | compile | `step: mvn -B -DskipTests install -Pcassandra2x-cql-full-tp-index` |
| W0+W1+W2-EOL | f4d-vmware-wavefront-adapter-for-istio | 3 | missing_tool | `docker build: exit code 1: 0.192 /bin/sh: groupadd: command not found` |
| W0+W1+W2-EOL | f4d-codejamninja-easyappointments-docker | 2 | syspkg_pinned | `step: apk add --no-cache         php7=7.0.32-r0         php7-common=7.0.32-r0         php7-fpm=7.0.32-r0         php7-ctype=7.0.32-r0         php7-curl=7.0.3...` |
| W0+W1+W2-EOL | f4d-tdtds-amazon-auth-proxy | 1 | lang_deps | `step: gem install bundler -v ">= 2.2.33" --no-document && bundle install --jobs=4 --retry=3` |
| W0+W1+W2-EOL | f4d-cumulusrdf-cumulusrdf | 3 | compile | `step: mvn -DskipTests install -Pcassandra2x-cql-full-tp-index` |
| W0+W1+W2-EOL | f4d-codejamninja-easyappointments-docker | 3 | syspkg_pinned | `step: apk add --no-cache     php7=7.0.32-r0     php7-common=7.0.32-r0     php7-fpm=7.0.32-r0     php7-gd=7.0.32-r0     php7-iconv=7.0.32-r0     php7-json=7.0...` |
| W0+W1+W2-EOL | f4d-azure-azure-relay-bridge | 1 | structure | `ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::tgpw913utyajqdxvpt1xdsq5...` |
| W0+W1+W2-EOL | f4d-rnzsgh-eks-workshop-sample-api-service-go | 1 | compile | `step: CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .` |
| W0+W1+W2-EOL | f4d-azure-azure-relay-bridge | 2 | compile | `step: dotnet publish azbridge.csproj -c Release -f net6.0 -p:SelfContained=false -r ubuntu-x64  -p:PublishTrimmed=false -o /app` |
| W0+W1+W2-EOL | f4d-tdtds-amazon-auth-proxy | 2 | lang_deps | `step: gem update --system &&     bundle update rack sinatra rack-protection stringio webrick json rexml &&     bundle install --path=vendor/bundle --without=...` |
| W0+W1+W2-EOL | f4d-rnzsgh-eks-workshop-sample-api-service-go | 2 | compile | `step: CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .` |
| W0+W1+W2-EOL | f4d-azure-azure-relay-bridge | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.36: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:6.0.36: mcr....` |
| W0+W1+W2-EOL | f4d-tdtds-amazon-auth-proxy | 3 | lang_deps | `step: gem install bundler -v ">= 2.2.33" && bundle _2.2.33_ config set --local path vendor/bundle && bundle _2.2.33_ install --without=development:test --job...` |
| W0+W1+W2-EOL | f4d-rnzsgh-eks-workshop-sample-api-service-go | 3 | compile | `step: CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .` |
| W0+W1+W2-EOL | f4d-skx-markdownshare-com | 1 | syspkg_other | `step: apt-get update &&     apt-get install --yes --no-cache --force-yes redis-server apache2 git libossp-uuid-perl libjson-perl libhtml-template-perl libmat...` |
| W0+W1+W2-EOL | f4d-pzread-judge | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache     python3.10     python3-pip     clang     gcc     g++     cmake     libcgroup-dev     git     sudo  ...` |
| W0+W1+W2-EOL | f4d-pzread-judge | 2 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache     python3.11     python3-pip     python3-venv     clang     gcc     g++     cmake     libcgroup-dev  ...` |
| W0+W1+W2-EOL | f4d-volkszaehler-volkszaehler-org | 1 | unclear | `step: apk add --no-cache postgresql-libs     && docker-php-ext-install pcntl pdo_mysql pdo_pgsql mysqli` |
| W0+W1+W2-EOL | f4d-skx-markdownshare-com | 2 | unclear | `step: cd /srv && git clone https://github.com/skx/markdown.share.git` |
| W0+W1+W2-EOL | f4d-pzread-judge | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache     python3     python3-pip     clang     gcc     g++     cmake     libcgroup-dev     git     sudo     acl` |
| W0+W1+W2-EOL | f4d-skx-markdownshare-com | 3 | syspkg_other | `step: apt-get update &&     apt-get install --yes --no-cache --force-yes     redis-server     apache2     libossp-uuid-perl     libjson-perl     libhtml-temp...` |
| W0+W1+W2-EOL | f4d-stripe-example-terminal-backend | 1 | lang_deps | `step: bundle install --no-cache` |
| W0+W1+W2-EOL | f4d-stripe-example-terminal-backend | 2 | lang_deps | `step: gem install bundler:2.3.24 --no-cache` |
| W0+W1+W2-EOL | f4d-unleash-unleash-client-dotnet | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:3.0-buster-slim: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:3.0...` |
| W0+W1+W2-EOL | f4d-stripe-example-terminal-backend | 3 | lang_deps | `step: bundle install --without development` |
| W0+W1+W2-EOL | f4d-volkszaehler-volkszaehler-org | 2 | unclear | `step: apk add --no-cache postgresql-libs     && docker-php-ext-install pcntl pdo_mysql pdo_pgsql mysqli` |
| W0+W1+W2-EOL | f4d-getnelson-slipway | 1 | unclear | `step: ./install-slipway` |
| W0+W1+W2-EOL | f4d-getnelson-slipway | 2 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-cache curl coreutils &&     rm -rf /var/lib/apt/lists/* &&     ln -s /usr/bin/sha1sum /usr/bin/shasum` |
| W0+W1+W2-EOL | f4d-getnelson-slipway | 3 | base_image | `ERROR: failed to build: failed to solve: gcr.io/distroless/cc:1.58.0: failed to resolve source metadata for gcr.io/distroless/cc:1.58.0: gcr.io/distroless/cc...` |
| W0+W1+W2-EOL | f4d-menezes-ssz-feature-express | 3 | lang_deps | `docker build: exit code 1: 3.230 npm error` |
| W0+W1+W2-EOL | f4d-driftphp-skeleton | 2 | syspkg_other | `step: apk add --no-cache php php-fpm php-curl php-openssl php-zlib php-gmp php-gnupg php-libsasl php-ncurses php-libxml2 php-xz php-libblkid php-libmount php...` |
| W0+W1+W2-EOL | f4d-driftphp-skeleton | 3 | syspkg_other | `step: apk add --no-cache     php     php-fpm     php-curl     php-openssl     php-zlib     php-xml     php-simplexml     php-dom     php-mbstring     php-tok...` |
| W0+W1+W2-EOL | f4d-c4urself-bump2version | 1 | unclear | `step: cd /.pyenv     && git fetch     && git checkout v1.2.15` |
| W0+W1+W2-EOL | f4d-geminabox-geminabox | 1 | lang_deps | `step: bundle install && apt-get clean && rm -rf /var/lib/apt/lists/* /usr/local/bundle/cache` |
| W0+W1+W2-EOL | f4d-geminabox-geminabox | 2 | structure | `ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::pev1f93go6wof38x7t8wbsn8...` |
| W0+W1+W2-EOL | f4d-unleash-unleash-client-dotnet | 2 | unclear | `build took longer than 10m0s` |
| W0+W1+W2-EOL | f4d-c4urself-bump2version | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache git-core mercurial && apt-get upgrade -y && rm -rf /var/lib/apt/lists/*` |
| W0+W1+W2-EOL | f4d-thecreazy-chiccocoin | 1 | missing_tool | `docker build: exit code 1: 0.223 /bin/sh: COPY: not found` |
| W0+W1+W2-EOL | f4d-thecreazy-chiccocoin | 2 | missing_tool | `exit code 127: mkdir /modules && COPY ./package.json /modules && cd /modules && npm install` |
| W0+W1+W2-EOL | f4d-thecreazy-chiccocoin | 3 | lang_deps | `docker build: exit code 1: 3.686 npm error Run "npm help ci" for more info` |
| W0+W1+W2-EOL | f4d-errbit-errbit | 1 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| W0+W1+W2-EOL | f4d-errbit-errbit | 2 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| W0+W1+W2-EOL | f4d-errbit-errbit | 3 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| W0+W1+W2-EOL | f4d-gbolo-aws-power-toggle | 3 | unclear | `step: apk add --no-cache make git &&     make frontend` |
| W0+W1+W2-EOL | f4d-kmlucy-docker-assistant-relay | 2 | lang_deps | `46.67 npm error A complete log of this run can be found in: /root/.npm/_logs/2026-11-28T23_36_10_268Z-debug-0.log` |
| W0+W1+W2-EOL | f4d-aiursoftweb-tracer | 3 | compile | `step: dotnet restore &&     dotnet add package System.Drawing.Common --version 4.7.2 &&     dotnet add package Microsoft.Data.SqlClient --version 5.1.3 &&   ...` |
| W0+W1+W2-EOL | f4d-malaohu-php-yahei-tz | 2 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-install-recommends         curl         libcurl3         linux-libc-dev         libxml2         apache2  ...` |
| W0+W1+W2-EOL | f4d-kmlucy-docker-assistant-relay | 3 | lang_deps | `step: npm install --save     xmldom@0.5.0     protobufjs@8.0.1     lodash@4.17.21     form-data@4.0.6     minimist@1.2.6     json-schema@0.4.0     plist@3.0....` |
| W0+W1+W2-EOL | f4d-chloerei-alipay-demo | 1 | lang_deps | `step: bundle install` |
| W0+W1+W2-EOL | f4d-chloerei-alipay-demo | 2 | lang_deps | `step: bundle install` |
| W0+W1+W2-EOL | f4d-snatch-dev-ntrada | 2 | compile | `step: dotnet publish src/Ntrada.Host -c Release -o out` |
| W0+W1+W2-EOL | f4d-chloerei-alipay-demo | 3 | lang_deps | `step: bundle install` |
| W0+W1+W2-EOL | f4d-phpdave11-php-survey-builder | 3 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-install-recommends sqlite3 &&     rm -rf /var/lib/apt/lists/* &&     mkdir -p /var/www/html/data &&     t...` |
| W0+W1+W2-EOL | f4d-steffendx-gonorth | 3 | unclear | `step: dotnet add package Scriban --version 7.2.2 &&     dotnet add package SixLabors.ImageSharp --version 4.1.2 &&     dotnet add package MongoDB.Driver --ve...` |
| W0+W1+W2-EOL | f4d-gigas002-gtiff2tiles | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.361: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:6.0.361: mc...` |
| W0+W1+W2-EOL | f4d-nabeelio-phpvms | 1 | unclear | `build took longer than 10m0s` |
| W0+W1+W2-EOL | f4d-serebrov-emoji-mart-vue | 2 | lang_deps | `docker build: exit code 1: 4.272 npm ERR! If you believe this might be a permissions issue, please double-check the` |
| W0+W1+W2-EOL | f4d-nabeelio-phpvms | 2 | unclear | `build took longer than 10m0s` |
| W0+W1+W2-EOL | f4d-nanotools-nanonodemonitor | 1 | missing_tool | `exit code 127: rm /var/www/html/Dockerfile /var/www/html/entry.sh &&     COPY entry.sh /entry.sh &&     chmod +x /entry.sh` |
| W0+W1+W2-EOL | f4d-nanotools-nanonodemonitor | 3 | unclear | `step: rm /var/www/html/Dockerfile /var/www/html/entry.sh &&     cp /entry.sh /entry.sh &&     chmod +x /entry.sh` |
| W0+W1+W2-EOL | f4d-nazar-pc-docker-phpmyadmin | 1 | unclear | `step: PHPMYADMIN_VERSION=5.0.2 &&  apt-get update &&  apt-get install -y --no-install-recommends   linux-libc-dev=5.10.262-1   apache2=2.4.67-1~deb11u3   apa...` |
| W0+W1+W2-EOL | f4d-nazar-pc-docker-phpmyadmin | 2 | syspkg_other | `step: apt-get update &&  apt-get install -y --no-install-recommends --only-upgrade linux-libc-dev apache2 apache2-bin apache2-data apache2-utils curl libcurl...` |
| W0+W1+W2-EOL | f4d-dmstr-docker-yii2-app | 2 | lang_deps | `step: composer install --prefer-dist --optimize-autoloader --no-dev &&     composer clear-cache &&     cp config/app.env-dist config/app.env &&     mkdir -p ...` |
| W0+W1+W2-EOL | f4d-dev-sec-example-puppet-hardening | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache puppet && rm -rf /var/lib/apt/lists/*` |
| W0+W1+W2-EOL | f4d-l3m0n-ctf-tools | 1 | syspkg_other | `step: echo "ctf ALL=NOPASSWD: ALL" > /etc/sudoers.d/ctf &&     apt-get update &&     apt-get -y install git virtualenvwrapper &&     rm -rf /var/lib/apt/lists/*` |
| W0+W1+W2-EOL | f4d-l3m0n-ctf-tools | 2 | missing_tool | `exit code 127: set -eux;     adduser ctf;     echo "ctf ALL=NOPASSWD: ALL" > /etc/sudoers.d/ctf` |
| W0+W1+W2-EOL | f4d-l3m0n-ctf-tools | 3 | missing_tool | `exit code 127: adduser ctf &&     echo "ctf ALL=NOPASSWD: ALL" > /etc/sudoers.d/ctf` |
| W0+W1+W2-EOL | f4d-vgaidarji-android-github-actions-build | 1 | syspkg_other | `step: apt-get update &&     DEBIAN_FRONTEND=noninteractive apt-get install -y --no-cache     openjdk-8-jdk-headless     curl     unzip     git     wget     c...` |
| W0+W1+W2-EOL | f4d-docker-hub-frolvlad-docker-alpine-python3 | 1 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 &&     if [ ! -e /usr/bin/python ]; then ln -sf python3 /usr/bin/python ; fi &&      ...` |
| W0+W1+W2-EOL | f4d-docker-hub-frolvlad-docker-alpine-python3 | 2 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 &&     if [ ! -e /usr/bin/python ]; then ln -sf python3 /usr/bin/python ; fi &&      ...` |
| W0+W1+W2-EOL | f4d-docker-hub-frolvlad-docker-alpine-python3 | 3 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 &&     if [ ! -e /usr/bin/python ]; then ln -sf python3 /usr/bin/python ; fi &&      ...` |
| W0+W1+W2-EOL | f4d-xaljer-docker-kodexplorer | 1 | unclear | `step: set -x   && apk add --no-cache --update         freetype libpng libjpeg-turbo         freetype-dev libpng-dev libjpeg-turbo-dev   && docker-php-ext-con...` |
| W0+W1+W2-EOL | f4d-xaljer-docker-kodexplorer | 2 | unclear | `step: set -x   && apk add --no-cache --update         freetype libpng libjpeg-turbo         freetype-dev libpng-dev libjpeg-turbo-dev   && docker-php-ext-con...` |
| W0+W1+W2-EOL | f4d-fortrabbit-phpco-docker | 3 | base_image | `ERROR: failed to build: failed to solve: php:7.4-cli-alpine3.17: failed to resolve source metadata for docker.io/library/php:7.4-cli-alpine3.17: docker.io/li...` |
| W0+W1+W2-EOL | f4d-xaljer-docker-kodexplorer | 3 | unclear | `step: set -x   && apk add --no-cache --update         freetype libpng libjpeg-turbo         freetype-dev libpng-dev libjpeg-turbo-dev   && docker-php-ext-con...` |
| W0+W1+W2-EOL | f4d-dwimberger-ldap-ad-it | 1 | base_image | `ERROR: failed to build: failed to solve: openjdk:8u382-jre-alpine: failed to resolve source metadata for docker.io/library/openjdk:8u382-jre-alpine: docker.i...` |
| W0+W1+W2-EOL | f4d-dwimberger-ldap-ad-it | 2 | base_image | `ERROR: failed to build: failed to solve: openjdk:8u412-jre-alpine: failed to resolve source metadata for docker.io/library/openjdk:8u412-jre-alpine: docker.i...` |
| W0+W1+W2-EOL | f4d-idoop-docker-apollo | 2 | unclear | `step: wget ${APOLLO_URL} -O apollo.tar.gz && tar -zxf apollo.tar.gz &&     rm apollo.tar.gz && test -e apollo-${VERSION} &&     sed -e "s/db_password=/db_pas...` |
| W0+W1+W2-EOL | f4d-bump-sh-github-action | 1 | unclear | `step: chmod +x /entrypoint.sh` |
| W0+W1+W2-EOL | f4d-erikap-docker-ruby-sinatra | 3 | missing_tool | `exit code 127: mkdir -p /usr/src/app && ADD startup.sh /` |
| Hybrid | demo-fastapi | 1 | lang_deps | `docker build: exit code 1: #10 4.102 ERROR: No matching distribution found for pip==26.2.0` |
| Hybrid | demo-fastapi | 2 | lang_deps | `docker build: exit code 1: #10 4.515 ERROR: No matching distribution found for anyio>=4.14.2` |
| Hybrid | demo-nodejs-web | 2 | syspkg_pinned | `step: apk add --no-cache     tar=7.5.21-r0     libcrypto1.1=1.1.1t-r2     libssl1.1=1.1.1t-r2     zlib=1.2.12-r2     apk-tools=2.12.6-r0     busybox=1.33.1-r...` |
| Hybrid | demo-nodejs-web | 3 | unclear | `step: apk add --no-cache --virtual .build-deps     python3=3.10.10-r0     make=4.3-r1     g++=12.2.1_git20221020-r0     && npm ci     && apk del .build-deps` |
| Hybrid | demo-golang-backend | 3 | lang_deps | `step: go get github.com/go-chi/chi/v5@5.4.0 &&     go mod download` |
| Hybrid | d3-astrbotdevs-astrbot | 1 | missing_tool | `exit code 127: uv pip install --no-cache-dir --system "pillow>=13.0.0"` |
| Hybrid | d3-glimesh-broadcast-box | 2 | lang_deps | `step: go get golang.org/x/crypto@0.58.1-0.20261009181718-2f1f834330b2     && go get golang.org/x/net@0.62.0     && go get golang.org/x/sys@0.44.0     && go g...` |
| Hybrid | d3-jfryy-qq | 2 | lang_deps | `step: go get golang.org/x/net@v0.62.0 golang.org/x/text@v0.41.0 golang.org/x/sys@v0.44.0 && go mod tidy` |
| Hybrid | d3-jfryy-qq | 3 | base_image | `ERROR: failed to build: failed to solve: golang:1.26-bullseye: failed to resolve source metadata for docker.io/library/golang:1.26-bullseye: docker.io/librar...` |
| Hybrid | d3-astrbotdevs-astrbot | 2 | lang_deps | `step: python -m pip install --upgrade pillow==13.0.0 --no-cache-dir --system` |
| Hybrid | d3-tracecathq-tracecat-prod | 1 | syspkg_pinned | `step: apk add --no-cache libc6-compat libcrypto3=3.5.9-r1 libssl3=3.5.9-r1 zlib=1.4-r0` |
| Hybrid | d3-tracecathq-tracecat-prod | 2 | compile | `69.35 src/components/tags-input.tsx(19,6): error TS2739: Type '{ activeTagIndex: number \| null; setActiveTagIndex: Dispatch<SetStateAction<number \| null>>;...` |
| Hybrid | d3-tracecathq-tracecat-prod | 3 | unclear | `ERROR: failed to build: failed to solve: lstat /app/node_modules: no such file or directory` |
| Hybrid | d3-badtuxx-girus-cli | 1 | lang_deps | `step: go mod verify &&     go get golang.org/x/net@v0.62.0 &&     go get golang.org/x/text@v0.41.0 &&     go get go.opentelemetry.io/otel/trace@v1.47.0 &&   ...` |
| Hybrid | d3-bruin-data-bruin | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache curl git && rm -rf /var/lib/apt/lists/*` |
| Hybrid | d3-bruin-data-bruin | 2 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache curl && rm -rf /var/lib/apt/lists/*` |
| Hybrid | d3-bruin-data-bruin | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache curl git && rm -rf /var/lib/apt/lists/*` |
| Hybrid | d3-cilium-tetragon-rthooks | 1 | syspkg_pinned | `step: apk add --no-cache shadow=4.16-p2     && addgroup -S tetragon     && adduser -S -G tetragon tetragon` |
| Hybrid | d3-raywangqvq-bilibilitoolpro | 1 | unclear | `build took longer than 10m0s` |
| Hybrid | d3-datawhores-of-scraper | 1 | base_image | `ERROR: failed to build: failed to solve: ghcr.io/astral-sh/uv:2024.12.25-python3.11-bookworm-slim: failed to resolve source metadata for ghcr.io/astral-sh/uv...` |
| Hybrid | d3-datawhores-of-scraper | 2 | syspkg_other | `step: apt-get update && apt-get install -y --no-install-recommends gosu && rm -rf /var/lib/apt/lists/* &&     cp ./scripts/entrypoint.sh /usr/local/bin/entry...` |
| Hybrid | d3-hanxi-xiaomusic-builder | 3 | missing_tool | `docker build: exit code 1: #16 0.176 /bin/sh: ./.venv/bin/pip: not found` |
| Hybrid | d3-lanyi1998-dnslog-go | 1 | unclear | `step: go get golang.org/x/net@v0.62.0 gopkg.in/yaml.v3@v3.0.1 && go mod tidy && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-w -s" mai...` |
| Hybrid | d3-marcopiovanello-yt-dlp-web-ui | 1 | unclear | `step: apk update &&     apk add --no-cache         ffmpeg         ca-certificates         curl         wget         gnutls         libcrypto3=3.3.7-r2       ...` |
| Hybrid | d3-raywangqvq-bilibilitoolpro | 2 | unclear | `build took longer than 10m0s` |
| Hybrid | d3-markqvist-nomadnet | 3 | missing_tool | `exit code 127: /opt/venv/bin/pip install --upgrade pip==26.2.0` |
| Hybrid | d3-projectdiscovery-httpx | 1 | syspkg_other | `step: apk upgrade --no-cache     && apk add --no-cache         ca-certificates@3.23         bind-tools@9.20.13-r0` |
| Hybrid | d3-projectdiscovery-httpx | 2 | unclear | `step: apk add --no-cache git build-base gcc musl-dev && go mod download` |
| Hybrid | d3-projectdiscovery-httpx | 3 | unclear | `step: apk add --no-cache git build-base gcc musl-dev &&     go mod download &&     go build ./cmd/httpx` |
| Hybrid | d3-marcopiovanello-yt-dlp-web-ui | 2 | unclear | `step: addgroup -S appgroup && adduser -S appuser -G appgroup && chown -R appuser:appgroup /app /downloads /config` |
| Hybrid | d3-vogler-free-games-claimer | 1 | syspkg_other | `step: apt-get update     && apt-get install --no-install-recommends -y curl ca-certificates gnupg     && mkdir -p /etc/apt/keyrings     && curl -fsSL https:/...` |
| Hybrid | d3-raywangqvq-bilibilitoolpro | 3 | unclear | `build took longer than 10m0s` |
| Hybrid | f4d-18f-content-guide | 1 | lang_deps | `step: bundle install` |
| Hybrid | d3-vogler-free-games-claimer | 2 | syspkg_other | `step: apt-get update     && apt-get install --no-install-recommends -y curl ca-certificates gnupg     && mkdir -p /etc/apt/keyrings     && curl -fsSL https:/...` |
| Hybrid | d3-unitycatalog-unitycatalog | 3 | syspkg_other | `step: apk add --no-cache bash && ./build/sbt -info clean package` |
| Hybrid | d3-vogler-free-games-claimer | 3 | syspkg_other | `step: apt-get update     && apt-get upgrade -y     && apt-get install --no-install-recommends -y curl ca-certificates gnupg     && mkdir -p /etc/apt/keyrings...` |
| Hybrid | f4d-3scale-3scale-toolbox | 1 | lang_deps | `step: bundle config --local silence_root_warning 1     && bundle config --local disable_shared_gems 1     && bundle config --local without "development test"...` |
| Hybrid | f4d-alexr1712-messenger-to-telegram | 3 | base_image | `#2 ERROR: pull access denied, repository does not exist or may require authorization: server message: insufficient_scope: authorization failed` |
| Hybrid | f4d-amiralies-metalarchives-api | 2 | lang_deps | `4.259 npm error A complete log of this run can be found in: /home/node/.npm/_logs/2026-11-29T01_48_12_494Z-debug-0.log` |
| Hybrid | f4d-18f-content-guide | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-install-recommends     imagemagick     libpq-dev     libssl-dev     libtiff-dev     libsqlite3-dev     libpng...` |
| Hybrid | f4d-appwish-graphqlapi | 1 | unclear | `ERROR: failed to build: failed to solve: circular dependency detected on stage: builder` |
| Hybrid | f4d-ardalis-specification | 1 | syspkg_pinned | `step: /bin/bash -c 'apt-get update &&     apt-get install -y --no-install-recommends         libperl5.32=5.32.1-4+deb11u5         perl=5.32.1-4+deb11u5      ...` |
| Hybrid | f4d-appwish-graphqlapi | 2 | compile | `step: ./gradlew shadowJar` |
| Hybrid | f4d-atifaziz-linqpadless | 1 | compile | `step: dotnet pack -c Release src` |
| Hybrid | f4d-atifaziz-linqpadless | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.426-alpine3.18: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:...` |
| Hybrid | f4d-atifaziz-linqpadless | 3 | compile | `step: dotnet pack -c Release src` |
| Hybrid | f4d-bizanc-bizanc-io-core | 1 | unclear | `step: dotnet restore Bizanc.io.Matching.sln` |
| Hybrid | f4d-centerforopenscience-cas-overlay | 1 | compile | `step: mvn clean package -P nocheck` |
| Hybrid | f4d-couchrest-couchrest-model | 1 | lang_deps | `step: bundle config set path vendor/bundle &&     bundle install --jobs=3 --retry=3 &&     bundle clean` |
| Hybrid | f4d-centerforopenscience-cas-overlay | 2 | compile | `step: mvn clean package -P nocheck` |
| Hybrid | f4d-code4sac-codeforsacramento-org | 1 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     libexpat1=2.2.6-2+deb10u7     libc6=2.28-10+deb10u4     git=1:2.20.1-2+deb10u9     lib...` |
| Hybrid | f4d-code4sac-codeforsacramento-org | 2 | syspkg_other | `step: apt-get update && apt-get upgrade -y --no-install-recommends && apt-get clean && rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-centerforopenscience-cas-overlay | 3 | compile | `step: mvn clean package -P nocheck` |
| Hybrid | f4d-digimarc-corp-whalerator | 1 | lang_deps | `docker build: exit code 1: 83.43 npm error /root/.npm/_logs/2026-11-29T02_04_30_687Z-eresolve-report.txt` |
| Hybrid | f4d-digimarc-corp-whalerator | 2 | lang_deps | `docker build: exit code 1: 75.02 npm error` |
| Hybrid | f4d-couchrest-couchrest-model | 3 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-digimarc-corp-whalerator | 3 | lang_deps | `docker build: exit code 1: 98.59 npm error /root/.npm/_logs/2026-11-29T02_08_12_064Z-eresolve-report.txt` |
| Hybrid | f4d-ety001-online-clipboard | 1 | base_image | `ERROR: failed to build: failed to solve: ety001/swoole:alpine-3.12: failed to resolve source metadata for docker.io/ety001/swoole:alpine-3.12: docker.io/ety0...` |
| Hybrid | f4d-ety001-online-clipboard | 2 | structure | `ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::m257lksukj1zdo8hzx2qpjsi...` |
| Hybrid | f4d-ety001-online-clipboard | 3 | syspkg_other | `step: apk --no-cache add php7 php7-fpm php7-swoole php7-redis nginx supervisor && mkdir -p /run/nginx && mkdir /dist` |
| Hybrid | f4d-eiriktsarpalis-typeshape | 2 | syspkg_pinned | `step: apt-get update &&  apt-get install -y --no-install-recommends   perl=5.32.1-4+deb11u5   perl-base=5.32.1-4+deb11u5   perl-modules-5.32=5.32.1-4+deb11u5...` |
| Hybrid | f4d-flix-tech-avro-serde-php | 1 | unclear | `step: apk add --no-cache --virtual .build-deps $PHPIZE_DEPS     && apk add --no-cache --virtual .runtime-deps git libzip-dev     && docker-php-source extract...` |
| Hybrid | f4d-eiriktsarpalis-typeshape | 3 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends         libperl5.32=5.32.1-4+deb11u5         perl=5.32.1-4+deb11u5         perl-base=5...` |
| Hybrid | f4d-flix-tech-avro-serde-php | 2 | unclear | `step: apk add --no-cache --virtual .build-deps $PHPIZE_DEPS     && apk add --no-cache --virtual .runtime-deps git libzip-dev     && docker-php-source extract...` |
| Hybrid | f4d-flores-moarcats-app | 1 | lang_deps | `step: gem install -v 2.4.22 bundler && bundle install` |
| Hybrid | f4d-flix-tech-avro-serde-php | 3 | unclear | `step: apk add --no-cache --virtual .build-deps $PHPIZE_DEPS     && apk add --no-cache --virtual .runtime-deps git libzip-dev     && apk add --no-cache openss...` |
| Hybrid | f4d-flores-moarcats-app | 2 | lang_deps | `step: bundle install` |
| Hybrid | f4d-flores-moarcats-app | 3 | base_image | `ERROR: failed to build: failed to solve: docker.io/library/ruby:2.7.8-alpine3.20: failed to resolve source metadata for docker.io/library/ruby:2.7.8-alpine3....` |
| Hybrid | f4d-hmbsbige-bilibilimangaautoclockin | 1 | unclear | `step: chown -R appuser:appgroup /app` |
| Hybrid | f4d-icemic-search-bakery-moe | 1 | lang_deps | `docker build: exit code 1: 6.163 npm ERR! notarget In most cases you or one of your dependencies are requesting` |
| Hybrid | f4d-icemic-search-bakery-moe | 2 | lang_deps | `docker build: exit code 1: 77.89 npm ERR! node-pre-gyp ERR! node-pre-gyp -v v0.14.0` |
| Hybrid | f4d-jaymoulin-guzzlehttp-cloudflare | 1 | unclear | `step: apk add wget --no-cache --virtual .build-deps &&     docker-php-ext-install -j$(nproc) bcmath &&     wget https://raw.githubusercontent.com/composer/ge...` |
| Hybrid | f4d-icemic-search-bakery-moe | 3 | unclear | `step: npm ci && npm run client-build && rm -rf node_modules && rm -rf client && npm ci --omit=dev` |
| Hybrid | f4d-jeffreyksmithjr-galapagos-nao | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache     build-essential     ca-certificates     curl     git     libblas-dev     liblapack-dev     libopenb...` |
| Hybrid | f4d-dsibilio-rsocket-demo | 3 | unclear | `step: chown -R appuser:appuser /app` |
| Hybrid | f4d-linux-china-mail-catcher | 2 | structure | `#9 ERROR: mkdir /usr/src/app: not a directory` |
| Hybrid | f4d-jeffreyksmithjr-galapagos-nao | 2 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     build-essential=12.2.0-14+deb9u1     git=1:2.11.0-3+deb9u7     curl=7.52.1-5+deb9u16  ...` |
| Hybrid | f4d-minglecm-doc-to-dash | 1 | lang_deps | `30.26 Could not find gem 'json'.` |
| Hybrid | f4d-jeffreyksmithjr-galapagos-nao | 3 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends     build-essential=12.2.0-14+deb11u1     git=1:2.39.2-1.1+deb12u1     curl=7.88.1-10+...` |
| Hybrid | f4d-ponkotuy-myfleetgirls | 1 | syspkg_other | `step: apk add --no-cache openjdk8-jre-headless curl` |
| Hybrid | f4d-minglecm-doc-to-dash | 3 | missing_tool | `exit code 127: apk update &&     apk add --no-cache     libzstd-dev=1.5.7+dfsg-1+deb13u1     libzstd1=1.5.7+dfsg-1+deb13u1     login.defs=1:4.17.4-2+deb13u1 ...` |
| Hybrid | f4d-robinmonjo-coincoin | 1 | compile | `step: make release` |
| Hybrid | f4d-robinmonjo-coincoin | 2 | compile | `step: make release` |
| Hybrid | f4d-robinmonjo-coincoin | 3 | compile | `step: make release` |
| Hybrid | f4d-wyhaya-updns | 1 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-install-recommends         libc-bin         libc6         libc-gconv-modules-extra         perl-base &&  ...` |
| Hybrid | f4d-wyhaya-updns | 2 | unclear | `step: useradd -m -u 1000 updns && chown -R updns:updns /root` |
| Hybrid | f4d-wyhaya-updns | 3 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends     libc-bin=2.43-2ubuntu2.7     libc-gconv-modules-extra=2.43-2ubuntu2.7     libc6=2....` |
| Hybrid | f4d-mixcore-mix-core | 2 | syspkg_pinned | `6.441 E: Version '20250419~deb12u1~deb11u1' for 'ca-certificates' was not found` |
| Hybrid | f4d-ronanrodrigo-frisbee | 1 | unclear | `step: chown -R swiftuser:swiftuser /package` |
| Hybrid | f4d-mixcore-mix-core | 3 | compile | `step: dotnet publish Mix.Cms.Web/Mixcore.csproj -c Release` |
| Hybrid | f4d-joseki-jl-joseki-jl | 3 | unclear | `step: julia -e 'using Pkg; Pkg.activate("."); Pkg.upgrade("Zlib_jll")'` |
| Hybrid | f4d-ronanrodrigo-frisbee | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache useradd &&     useradd -ms /bin/bash swiftuser &&     rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-mbraceproject-fspickler | 1 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     git=1:2.20.1-2+deb10u9     ca-certificates     && rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-edgurgel-httparrot | 2 | base_image | `ERROR: failed to build: failed to solve: elixir:1.12.5-alpine3.18: failed to resolve source metadata for docker.io/library/elixir:1.12.5-alpine3.18: docker.i...` |
| Hybrid | f4d-dotenv-linter-dotenv-linter | 2 | base_image | `ERROR: failed to build: failed to solve: rust:1.79.0-musl: failed to resolve source metadata for docker.io/library/rust:1.79.0-musl: docker.io/library/rust:1...` |
| Hybrid | f4d-mbraceproject-fspickler | 3 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends         git=1:2.20.1-2+deb10u9         curl=7.64.0-4+deb10u9         libssl1.1=1.1.1n-...` |
| Hybrid | f4d-fsprojects-fsharp-formatting | 1 | syspkg_other | `step: apt-get update && apt-get upgrade -y && apt-get clean && rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-wassuphq-wassup | 1 | base_image | `ERROR: failed to build: failed to solve: elixir:1.9.2-alpine3.16: failed to resolve source metadata for docker.io/library/elixir:1.9.2-alpine3.16: docker.io/...` |
| Hybrid | f4d-fsprojects-fsharp-formatting | 3 | missing_tool | `exit code 127: echo 'echo $GITHUB_TOKEN' > $GIT_ASKPASS &&  chmod +x $GIT_ASKPASS &&  ARG GIT_USER_NAME &&  ARG GIT_USER_EMAIL &&  git config --global user.n...` |
| Hybrid | f4d-wassuphq-wassup | 2 | base_image | `ERROR: failed to build: failed to solve: elixir:1.14.2-alpine3.18: failed to resolve source metadata for docker.io/library/elixir:1.14.2-alpine3.18: docker.i...` |
| Hybrid | f4d-poeticoding-phoenix-chat-example | 1 | lang_deps | `step: mix hex.pm update --all &&     mix deps.get --only prod &&     mix deps.compile --only prod &&     mix compile --warnings-as-errors &&     mix phx.digest` |
| Hybrid | f4d-kpcyrd-mini-docker-rust | 2 | unclear | `step: chown appuser:appuser /mini-docker-rust` |
| Hybrid | f4d-poeticoding-phoenix-chat-example | 2 | structure | `ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::r9x40d1dargzvtlr74wjdgc3...` |
| Hybrid | f4d-poeticoding-phoenix-chat-example | 3 | lang_deps | `step: mix local.hex --force &&  mix local.rebar --force &&     mix do deps.get, deps.compile &&     mix do compile, phx.digest` |
| Hybrid | f4d-kpcyrd-mini-docker-rust | 3 | unclear | `step: addgroup -S appgroup && adduser -S appuser -G appgroup && chown -R appuser:appgroup /` |
| Hybrid | f4d-izelnakri-paper-trail | 1 | lang_deps | `step: echo "y" \| mix local.hex --if-missing && echo "y" \| mix local.rebar --if-missing` |
| Hybrid | f4d-izelnakri-paper-trail | 2 | lang_deps | `step: mix deps.get && MIX_ENV=test mix deps.compile &&   MIX_ENV=$MIX_ENV mix deps.compile` |
| Hybrid | f4d-izelnakri-paper-trail | 3 | lang_deps | `step: echo "y" \| mix local.hex --if-missing && echo "y" \| mix local.rebar --if-missing` |
| Hybrid | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 1 | missing_tool | `docker build: exit code 1: 0.086 /bin/sh: line 1: microdnf: command not found` |
| Hybrid | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 2 | missing_tool | `docker build: exit code 1: 0.080 /bin/sh: line 1: microdnf: command not found` |
| Hybrid | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 3 | missing_tool | `docker build: exit code 1: 0.499 /bin/sh: line 1: microdnf: command not found` |
| Hybrid | f4d-saltside-thrifter | 1 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-cache &&     rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-realestate-com-au-akamai-rspec | 1 | syspkg_other | `step: apt-get update && apt-get upgrade -y && rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-testlinkopensourcetrms-testlink-code | 1 | unclear | `build took longer than 10m0s` |
| Hybrid | f4d-saltside-thrifter | 2 | lang_deps | `step: bundle install -j $(nproc)` |
| Hybrid | f4d-saltside-thrifter | 3 | lang_deps | `step: bundle install -j $(nproc) --no-cache` |
| Hybrid | f4d-testlinkopensourcetrms-testlink-code | 2 | syspkg_pinned | `step: apt-get update -q &&     apt-get install -yqq --force-yes     libssl1.1=1.1.1-1ubuntu2.1~18.04.23     openssl=1.1.1-1ubuntu2.1~18.04.23     libssl1.0-d...` |
| Hybrid | f4d-elixir-waffle-waffle-ecto | 1 | lang_deps | `step: mix deps.get && mix deps.compile` |
| Hybrid | f4d-elixir-waffle-waffle-ecto | 2 | unclear | `step: apk upgrade --no-cache musl=1.2.3-r4 musl-utils=1.2.3-r4 busybox=1.35.0-r18 ssl_client=1.35.0-r18 &&     mix local.hex --force &&     mix local.rebar -...` |
| Hybrid | f4d-elixir-waffle-waffle-ecto | 3 | base_image | `ERROR: failed to build: failed to solve: elixir:1.17-alpine3.19: failed to resolve source metadata for docker.io/library/elixir:1.17-alpine3.19: docker.io/li...` |
| Hybrid | f4d-realestate-com-au-akamai-rspec | 2 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     apt-get install -y --no-install-recommends         curl         libcurl3       ...` |
| Hybrid | f4d-testlinkopensourcetrms-testlink-code | 3 | unclear | `step: groupadd -r www-data && useradd -r -g www-data -s /bin/false www-data` |
| Hybrid | f4d-realestate-com-au-akamai-rspec | 3 | lang_deps | `step: bundle install` |
| Hybrid | f4d-matteosister-gitelephant | 1 | unclear | `step: apk update     && apk add --no-cache git zlib-dev     && git config --global user.email "test@gitelephant.org"     && git config --global user.name "Gi...` |
| Hybrid | f4d-matteosister-gitelephant | 2 | compile | `step: php -r "readfile('https://getcomposer.org/installer');" > composer-setup.php     && php composer-setup.php     && php -r "unlink('composer-setup.php');...` |
| Hybrid | f4d-matteosister-gitelephant | 3 | syspkg_pinned | `step: apk update     && apk add --no-cache         git         zlib-dev         curl=7.79.1-r1         libcurl=7.79.1-r1         libcrypto1.1=1.1.1n-r0      ...` |
| Hybrid | f4d-kevoree-kevoree | 3 | syspkg_pinned | `step: apk add --no-cache     curl=7.66.0-r5     libcurl=7.66.0-r5     sqlite-libs=3.28.0-r3     musl=1.1.20-r6     musl-utils=1.1.20-r6     freetype=2.9.1-r3...` |
| Hybrid | f4d-dejalus-djlu | 3 | base_image | `ERROR: failed to build: failed to solve: php:8.3-slim: failed to resolve source metadata for docker.io/library/php:8.3-slim: docker.io/library/php:8.3-slim: ...` |
| Hybrid | f4d-zachsaw-binaron-serializer | 1 | unclear | `step: dotnet test -c Release -v n` |
| Hybrid | f4d-ropensci-fishbaseapi | 1 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends         libwebp-dev=0.6.1-2+deb10u3         libwebp6=0.6.1-2+deb10u3         libwebpde...` |
| Hybrid | f4d-ropensci-fishbaseapi | 2 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     apt-get install -y --no-install-recommends build-essential libssl-dev libyaml-d...` |
| Hybrid | f4d-zachsaw-binaron-serializer | 2 | compile | `step: sed -i 's/\\\\/\\//g' Binaron.Serializer.sln &&     dotnet test -c Release -v n &&     dotnet publish -c Release` |
| Hybrid | f4d-zachsaw-binaron-serializer | 3 | unclear | `step: dotnet test -c Release -v n` |
| Hybrid | f4d-vmware-wavefront-adapter-for-istio | 1 | unclear | `step: tdnf --refresh --no-cache install -y openssl-1.0.2ze-2.ph2.x86_64` |
| Hybrid | f4d-troessner-reek | 2 | lang_deps | `step: gem install bundler -v '>= 2.2.33'` |
| Hybrid | f4d-vmware-wavefront-adapter-for-istio | 2 | base_image | `ERROR: failed to build: failed to solve: photon:2.0-20210916: failed to resolve source metadata for docker.io/library/photon:2.0-20210916: docker.io/library/...` |
| Hybrid | f4d-troessner-reek | 3 | structure | `ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::vywo0qyastcs1jtcbgqry3t3...` |
| Hybrid | f4d-codejamninja-easyappointments-docker | 1 | syspkg_pinned | `step: apk add --no-cache     php7=7.0.32-r0     php7-common=7.0.32-r0     php7-fpm=7.0.32-r0     php7-gd=7.0.32-r0     php7-iconv=7.0.32-r0     php7-json=7.0...` |
| Hybrid | f4d-cumulusrdf-cumulusrdf | 1 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends         curl=7.38.0-4+deb8u16         libcurl3=7.38.0-4+deb8u16         libcurl3-gnutl...` |
| Hybrid | f4d-vmware-wavefront-adapter-for-istio | 3 | missing_tool | `docker build: exit code 1: 0.073 /bin/sh: groupadd: command not found` |
| Hybrid | f4d-tdtds-amazon-auth-proxy | 1 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-install-recommends         libpq5         imagemagick         libyaml-0-2         libssl1.1         libre...` |
| Hybrid | f4d-codejamninja-easyappointments-docker | 3 | syspkg_pinned | `step: apk add --no-cache     php7=7.0.32-r0     php7-common=7.0.32-r0     php7-fpm=7.0.32-r0     php7-gd=7.0.32-r0     php7-iconv=7.0.32-r0     php7-json=7.0...` |
| Hybrid | f4d-azure-azure-relay-bridge | 1 | compile | `step: dotnet publish azbridge.csproj -c Release -f net6.0 -p:SelfContained=false -r ubuntu-x64  -p:PublishTrimmed=false -o /app` |
| Hybrid | f4d-tdtds-amazon-auth-proxy | 2 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     libpq5=13.23-0+deb11u4     && rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-tdtds-amazon-auth-proxy | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-install-recommends     build-essential     libpq-dev     libmariadb-dev     libmagickwand-dev     libxml2-dev...` |
| Hybrid | f4d-rnzsgh-eks-workshop-sample-api-service-go | 2 | compile | `step: CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .` |
| Hybrid | f4d-skx-markdownshare-com | 1 | unclear | `step: cd /srv && git clone https://github.com/skx/markdown.share.git` |
| Hybrid | f4d-rnzsgh-eks-workshop-sample-api-service-go | 3 | compile | `step: CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .` |
| Hybrid | f4d-pzread-judge | 1 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-cache     python3     python3-pip     clang     gcc     g++     cmake     libcgroup-dev     git     sudo ...` |
| Hybrid | f4d-skx-markdownshare-com | 3 | syspkg_other | `step: apt-get update &&     apt-get install --yes --no-cache         redis-server         apache2         libossp-uuid-perl         libjson-perl         libh...` |
| Hybrid | f4d-pzread-judge | 2 | lang_deps | `step: pip3 install --no-cache-dir     "PyYAML>=5.4"     "certifi>=2026.10.18"     "tornado>=6.6.1"     "urllib3>=2.8.0"     "Pygments>=2.20.0"     "Babel>=2....` |
| Hybrid | f4d-stripe-example-terminal-backend | 1 | lang_deps | `step: bundle install --no-document &&     bundle clean` |
| Hybrid | f4d-stripe-example-terminal-backend | 2 | lang_deps | `step: bundle install --no-cache` |
| Hybrid | f4d-stripe-example-terminal-backend | 3 | lang_deps | `step: bundle install` |
| Hybrid | f4d-pzread-judge | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache     python3     python3-pip     clang     gcc     g++     cmake     libcgroup-dev     git     acl` |
| Hybrid | f4d-getnelson-slipway | 1 | unclear | `step: ./install-slipway` |
| Hybrid | f4d-getnelson-slipway | 2 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-cache curl coreutils &&     rm -rf /var/lib/apt/lists/* &&     ln -s /usr/bin/sha1sum /usr/bin/shasum` |
| Hybrid | f4d-volkszaehler-volkszaehler-org | 2 | unclear | `step: apk add --no-cache postgresql-libs postgresql-dev     && docker-php-ext-install pcntl pdo_mysql pdo_pgsql mysqli     && apk del postgresql-dev     && a...` |
| Hybrid | f4d-unleash-unleash-client-dotnet | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/aspnet:3.0-buster: failed to resolve source metadata for mcr.microsoft.com/dotnet/aspnet:3....` |
| Hybrid | f4d-getnelson-slipway | 3 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-cache curl coreutils &&     ln -s /usr/bin/sha1sum /usr/bin/shasum &&     apt-get clean` |
| Hybrid | f4d-volkszaehler-volkszaehler-org | 3 | unclear | `step: apk add --no-cache postgresql-libs     && docker-php-ext-install pcntl pdo_mysql pdo_pgsql mysqli     && apk del postgresql-libs` |
| Hybrid | f4d-menezes-ssz-feature-express | 3 | lang_deps | `docker build: exit code 1: 1.651 npm error` |
| Hybrid | f4d-c4urself-bump2version | 1 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache git-core mercurial && rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-driftphp-skeleton | 2 | lang_deps | `step: composer install -n --prefer-dist --no-dev --no-suggest &&     composer dump-autoload -n --no-dev --optimize` |
| Hybrid | f4d-driftphp-skeleton | 3 | syspkg_other | `step: apk add --no-cache php8.2 php8.2-cli php8.2-fpm php8.2-pdo php8.2-pgsql php8.2-mysql php8.2-opcache php8.2-redis php8.2-gd php8.2-mbstring php8.2-xml p...` |
| Hybrid | f4d-unleash-unleash-client-dotnet | 3 | compile | `step: dotnet build "WebApplication.csproj" -c Release -o /app/build` |
| Hybrid | f4d-geminabox-geminabox | 1 | lang_deps | `step: bundle install` |
| Hybrid | f4d-c4urself-bump2version | 2 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache git-core mercurial` |
| Hybrid | f4d-geminabox-geminabox | 3 | structure | `#9 ERROR: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::rd4yx4bo41cq9e3c81g44kew9: "/Gemfile.lock": not found` |
| Hybrid | f4d-c4urself-bump2version | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache git-core mercurial && rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-thecreazy-chiccocoin | 1 | missing_tool | `docker build: exit code 1: 0.155 /bin/sh: COPY: not found` |
| Hybrid | f4d-thecreazy-chiccocoin | 2 | missing_tool | `0.094 /bin/sh: COPY: not found` |
| Hybrid | f4d-thecreazy-chiccocoin | 3 | lang_deps | `docker build: exit code 1: 1.891 npm error Run "npm help ci" for more info` |
| Hybrid | f4d-lepiaf-sapient-bundle | 1 | syspkg_other | `step: apt-get update && apt-get upgrade -y --no-install-recommends && rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-senvardarsemih-generic-for-core | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/aspnet:6.0.27-buster-slim: failed to resolve source metadata for mcr.microsoft.com/dotnet/a...` |
| Hybrid | f4d-errbit-errbit | 1 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| Hybrid | f4d-errbit-errbit | 2 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| Hybrid | f4d-aiursoftweb-tracer | 3 | compile | `step: dotnet restore &&     dotnet add package System.Drawing.Common --version 4.7.2 &&     dotnet add package Microsoft.Data.SqlClient --version 5.1.3 &&   ...` |
| Hybrid | f4d-errbit-errbit | 3 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| Hybrid | f4d-gbolo-aws-power-toggle | 3 | syspkg_other | `step: apk add --no-cache ca-certificates &&       addgroup -S appgroup &&       adduser -S appuser -G appgroup -u 65534 &&       mkdir -p /opt/aws-pt/fronten...` |
| Hybrid | f4d-kmlucy-docker-assistant-relay | 2 | lang_deps | `15.17 npm error A complete log of this run can be found in: /root/.npm/_logs/2026-11-29T03_56_54_518Z-debug-0.log` |
| Hybrid | f4d-chloerei-alipay-demo | 1 | lang_deps | `step: bundle update nokogiri rack activesupport bundler concurrent-ruby rubyzip openssl actionpack actionview websocket-driver addressable loofah rails-html-...` |
| Hybrid | f4d-chloerei-alipay-demo | 2 | lang_deps | `step: bundle update --no-cache` |
| Hybrid | f4d-chloerei-alipay-demo | 3 | lang_deps | `step: bundle install --no-cache` |
| Hybrid | f4d-malaohu-php-yahei-tz | 1 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-snatch-dev-ntrada | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/core/aspnet:3.1.42: failed to resolve source metadata for mcr.microsoft.com/dotnet/core/asp...` |
| Hybrid | f4d-malaohu-php-yahei-tz | 2 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     apt-get clean &&     rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-malaohu-php-yahei-tz | 3 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     apt-get clean &&     rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-phpdave11-php-survey-builder | 1 | syspkg_other | `docker build: exit code 1: 16.87 E: Failed to fetch http://deb.debian.org/debian-security/pool/updates/main/g/glib2.0/libglib2.0-0_2.66.8-1%2bdeb11u8_amd64.d...` |
| Hybrid | f4d-phpdave11-php-survey-builder | 2 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends     apache2=2.4.67-1~deb11u3     apache2-bin=2.4.67-1~deb11u3     apache2-data=2.4.67-...` |
| Hybrid | f4d-phpdave11-php-survey-builder | 3 | syspkg_other | `docker build: exit code 1: 6.931 E: Failed to fetch http://deb.debian.org/debian-security/pool/updates/main/g/glib2.0/libglib2.0-0_2.66.8-1%2bdeb11u8_amd64.d...` |
| Hybrid | f4d-steffendx-gonorth | 3 | unclear | `step: dotnet add package Scriban --version 7.2.2 &&     dotnet add package SixLabors.ImageSharp --version 4.1.2 &&     dotnet add package MongoDB.Driver --ve...` |
| Hybrid | f4d-nabeelio-phpvms | 1 | unclear | `build took longer than 10m0s` |
| Hybrid | f4d-hanhan1978-docker-laravel54-skelton | 2 | unclear | `step: apk upgrade --update     && apk add --no-cache        nginx     && docker-php-ext-install mcrypt     && docker-php-ext-install pdo_mysql     && docker-...` |
| Hybrid | f4d-serebrov-emoji-mart-vue | 3 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends     libpython2.7-minimal=2.7.16-2+deb10u4     libpython2.7-stdlib=2.7.16-2+deb10u4    ...` |
| Hybrid | f4d-rob3139-parse-server-example | 2 | unclear | `step: groupadd --system --gid 1001 node &&     useradd --system --uid 1001 --gid node --home-dir /parse parse` |
| Hybrid | f4d-nazar-pc-docker-phpmyadmin | 1 | unclear | `step: PHPMYADMIN_VERSION=5.0.2 &&  apt-get update &&  apt-get install -y --no-install-recommends   linux-libc-dev=5.10.262-1   apache2=2.4.67-1~deb11u3   apa...` |
| Hybrid | f4d-nazar-pc-docker-phpmyadmin | 2 | syspkg_other | `step: apt-get update &&  apt-get upgrade -y --no-install-recommends &&  apt-get clean &&  rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-dmstr-docker-yii2-app | 2 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends         imagemagick=8:6.9.11.60+dfsg-1.3+deb11u16         apache2=2.4.67-1~deb11u3    ...` |
| Hybrid | f4d-dev-sec-example-puppet-hardening | 1 | syspkg_pinned | `docker build: exit code 1: 9.852 E: Version '3.4.3-1ubuntu1.3' for 'puppet' was not found` |
| Hybrid | f4d-l3m0n-ctf-tools | 1 | missing_tool | `exit code 127: set -eux;     adduser ctf;     echo "ctf ALL=NOPASSWD: ALL" > /etc/sudoers.d/ctf;     apt-get update;     apt-get install -y --no-cache git vi...` |
| Hybrid | f4d-l3m0n-ctf-tools | 2 | missing_tool | `exit code 127: set -eux;     adduser ctf;     echo "ctf ALL=NOPASSWD: ALL" > /etc/sudoers.d/ctf;     chown -R ctf.ctf /home/ctf` |
| Hybrid | f4d-l3m0n-ctf-tools | 3 | missing_tool | `exit code 127: adduser ctf &&     chown -R ctf.ctf /home/ctf/tools` |
| Hybrid | f4d-dev-sec-example-puppet-hardening | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-cache puppet && rm -rf /var/lib/apt/lists/*` |
| Hybrid | f4d-onfido-k8s-rabbit-pod-autoscaler | 1 | syspkg_pinned | `step: apk add --no-cache --update curl=7.66.0-r5 bash jq bc libcrypto1.1=1.1.1k-r0 libssl1.1=1.1.1k-r0     && cd /usr/local/bin     && curl -O https://storag...` |
| Hybrid | f4d-onfido-k8s-rabbit-pod-autoscaler | 3 | syspkg_pinned | `step: apk add --no-cache --update     libcrypto1.1=1.1.1k-r0     libssl1.1=1.1.1k-r0     curl=7.66.0-r5     libcurl=7.66.0-r5     musl=1.1.20-r6     musl-uti...` |
| Hybrid | f4d-nabeelio-phpvms | 3 | missing_tool | `0.174 /bin/sh: composer: not found` |
| Hybrid | f4d-docker-hub-frolvlad-docker-alpine-python3 | 1 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 libcrypto3=3.0.19-r0 libssl3=3.0.19-r0 &&     if [ ! -e /usr/bin/python ]; then ln -s...` |
| Hybrid | f4d-docker-hub-frolvlad-docker-alpine-python3 | 2 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 &&     if [ ! -e /usr/bin/python ]; then ln -sf python3 /usr/bin/python ; fi &&      ...` |
| Hybrid | f4d-docker-hub-frolvlad-docker-alpine-python3 | 3 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 &&     if [ ! -e /usr/bin/python ]; then ln -sf python3 /usr/bin/python ; fi &&      ...` |
| Hybrid | f4d-kieranajp-k8s-php-fpm | 3 | syspkg_pinned | `step: set -ex     && apk upgrade --no-cache     && apk add --no-cache curl=7.79.1-r1 libcurl=7.79.1-r1 libcrypto1.1=1.1.1n-r0 libssl1.1=1.1.1n-r0 openssl=1.1...` |
| Hybrid | f4d-xaljer-docker-kodexplorer | 1 | unclear | `step: set -x   && apk add --no-cache --update         freetype libpng libjpeg-turbo         freetype-dev libpng-dev libjpeg-turbo-dev   && docker-php-ext-con...` |
| Hybrid | f4d-fortrabbit-phpco-docker | 3 | base_image | `ERROR: failed to build: failed to solve: php:7.4-cli-alpine3.17: failed to resolve source metadata for docker.io/library/php:7.4-cli-alpine3.17: docker.io/li...` |
| Hybrid | f4d-dwimberger-ldap-ad-it | 1 | base_image | `ERROR: failed to build: failed to solve: openjdk:8u412-jre-alpine: failed to resolve source metadata for docker.io/library/openjdk:8u412-jre-alpine: docker.i...` |
| Hybrid | f4d-xaljer-docker-kodexplorer | 2 | unclear | `step: set -x   && apk add --no-cache --update         freetype libpng libjpeg-turbo         freetype-dev libpng-dev libjpeg-turbo-dev   && docker-php-ext-con...` |
| Hybrid | f4d-dwimberger-ldap-ad-it | 2 | base_image | `ERROR: failed to build: failed to solve: openjdk:8u412-jre-alpine: failed to resolve source metadata for docker.io/library/openjdk:8u412-jre-alpine: docker.i...` |
| Hybrid | f4d-xaljer-docker-kodexplorer | 3 | unclear | `step: set -x   && apk update   && apk add --no-cache         wget         bash         freetype         libpng         libjpeg-turbo         freetype-dev    ...` |
| Hybrid | f4d-headmelted-archie | 2 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends         libsystemd0=232-25+deb9u14         libudev1=232-25+deb9u14 &&     apt-get clea...` |
| Hybrid | f4d-headmelted-archie | 3 | unclear | `step: echo "Tag is [${DOCKER_TAG}]." && if [ "${DOCKER_TAG}" != "base" ]; then /bin/bash -c "export ARCHIE_DOCKER_TAG=${DOCKER_TAG}; . /root/kitchen/tools/ar...` |
| Hybrid | f4d-idoop-docker-apollo | 3 | syspkg_pinned | `step: apk add --no-cache     curl=7.66.0-r5     sqlite-libs=3.28.0-r3     musl=1.1.20-r6     musl-utils=1.1.20-r6     freetype=2.9.1-r3     libbz2=1.0.6-r7  ...` |
| Hybrid | f4d-pamendoz-personaldockercompose | 1 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-cache     supervisor     libzstd1=1.5.7+dfsg-1+deb13u1     login.defs=1:4.17.4-2+deb13u1     passwd=1:4.17.4-...` |
| Hybrid+B | demo-fastapi | 1 | lang_deps | `#11 0.713 ERROR: Could not find a version that satisfies the requirement python-multipart>=0.0.31 (from versions: 0.0.1, 0.0.2, 0.0.3, 0.0.4, 0.0.5, 0.0.6, 0...` |
| Hybrid+B | demo-fastapi | 2 | lang_deps | `2.900 ERROR: Could not find a version that satisfies the requirement python-multipart>=0.0.31 (from versions: 0.0.1, 0.0.2, 0.0.3, 0.0.4, 0.0.5, 0.0.6, 0.0.7...` |
| Hybrid+B | demo-express-backend | 3 | lang_deps | `1.558 npm error     Include the workspace root when workspaces are enabled for a command.` |
| Hybrid+B | d3-jfryy-qq | 1 | unclear | `step: go get golang.org/x/net@v0.62.0 golang.org/x/text@v0.41.0 golang.org/x/sys@v0.44.0 && go mod tidy && go build -o bin/qq -ldflags="-linkmode external -e...` |
| Hybrid+B | d3-jfryy-qq | 2 | lang_deps | `step: go get golang.org/x/net@v0.62.0 golang.org/x/text@v0.41.0 golang.org/x/sys@v0.44.0 && go mod tidy` |
| Hybrid+B | d3-glimesh-broadcast-box | 2 | unclear | `step: apk add --no-cache git &&     go get golang.org/x/crypto@0.58.1-0.20261009181718-2f1f834330b2 &&     go get golang.org/x/net@0.62.0 &&     go get golan...` |
| Hybrid+B | d3-tracecathq-tracecat-prod | 1 | lang_deps | `step: npm install -g corepack@0.31.0 && corepack --version && corepack enable pnpm && pnpm update next@16.4.5 brace-expansion@5.0.12 nanoid@3.3.18 sharp@0.35...` |
| Hybrid+B | d3-astrbotdevs-astrbot | 2 | lang_deps | `step: python -m pip install --upgrade pillow==13.0.0 --no-cache-dir --system` |
| Hybrid+B | d3-tracecathq-tracecat-prod | 2 | compile | `88.89 src/components/tags-input.tsx(19,6): error TS2739: Type '{ activeTagIndex: number \| null; setActiveTagIndex: Dispatch<SetStateAction<number \| null>>;...` |
| Hybrid+B | d3-raywangqvq-bilibilitoolpro | 1 | unclear | `build took longer than 10m0s` |
| Hybrid+B | d3-hanxi-xiaomusic-builder | 2 | unclear | `step: pdm install --prod --no-editable --override pillow==13.0.0 xiaomusic==0.5.8` |
| Hybrid+B | d3-lanyi1998-dnslog-go | 1 | unclear | `step: go get golang.org/x/net@v0.62.0 gopkg.in/yaml.v3@v3.0.1 && go mod tidy && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-w -s" mai...` |
| Hybrid+B | d3-raywangqvq-bilibilitoolpro | 2 | unclear | `build took longer than 10m0s` |
| Hybrid+B | d3-projectdiscovery-httpx | 1 | syspkg_other | `step: apk upgrade --no-cache     && apk add --no-cache         ca-certificates@3.23         bind-tools@9.20.13-r0` |
| Hybrid+B | d3-projectdiscovery-httpx | 3 | lang_deps | `step: go get golang.org/x/crypto@0.58.1-0.20261009181718-2f1f834330b2     golang.org/x/net@0.62.0     golang.org/x/text@0.41.0     github.com/klauspost/compr...` |
| Hybrid+B | d3-unitycatalog-unitycatalog | 1 | syspkg_other | `step: apk add --no-cache bash addgroup -S $USER adduser -S -G $USER $USER chmod -R 550 $HOME mkdir -p $HOME/etc/ chmod -R 770 $HOME/etc/ chown -R $USER:$USER...` |
| Hybrid+B | d3-vogler-free-games-claimer | 1 | lang_deps | `step: ln -s /usr/share/novnc/vnc_auto.html /usr/share/novnc/index.html     && pip install --no-cache-dir apprise` |
| Hybrid+B | f4d-18f-content-guide | 1 | lang_deps | `step: bundle install --no-cache` |
| Hybrid+B | f4d-18f-content-guide | 2 | unclear | `step: apt-get update &&     apt-get install -y --no-install-recommends build-essential libpq-dev libyaml-dev libssl-dev &&     rm -rf /var/lib/apt/lists/* &&...` |
| Hybrid+B | d3-unitycatalog-unitycatalog | 3 | syspkg_other | `step: apk add --no-cache bash && ./build/sbt -info clean package` |
| Hybrid+B | f4d-3scale-3scale-toolbox | 1 | lang_deps | `step: bundle install     && bundle binstubs 3scale_toolbox` |
| Hybrid+B | f4d-18f-content-guide | 3 | syspkg_other | `step: apt-get update && apt-get install -y --no-install-recommends     imagemagick     libpq-dev     libssl-dev     libtiff-dev     libsqlite3-dev     libpng...` |
| Hybrid+B | f4d-amiralies-metalarchives-api | 2 | lang_deps | `3.938 npm error A complete log of this run can be found in: /home/node/.npm/_logs/2026-11-29T06_33_14_278Z-debug-0.log` |
| Hybrid+B | f4d-amiralies-metalarchives-api | 3 | lang_deps | `2.931 npm error A complete log of this run can be found in: /home/nodejs/.npm/_logs/2026-11-29T06_34_29_672Z-debug-0.log` |
| Hybrid+B | f4d-appwish-graphqlapi | 1 | unclear | `ERROR: failed to build: failed to solve: circular dependency detected on stage: builder` |
| Hybrid+B | f4d-ardalis-specification | 1 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y &&     apt-get clean &&     rm -rf /var/lib/apt/lists/*` |
| Hybrid+B | f4d-appwish-graphqlapi | 2 | compile | `step: ./gradlew shadowJar` |
| Hybrid+B | f4d-ardalis-specification | 2 | missing_tool | `0.066 /bin/sh: /bin/bash: not found` |
| Hybrid+B | f4d-atifaziz-linqpadless | 1 | compile | `step: dotnet pack -c Release src` |
| Hybrid+B | f4d-appwish-graphqlapi | 3 | compile | `step: chmod +x gradlew &&     echo "configurations { all { resolutionStrategy { force 'com.fasterxml.jackson.core:jackson-databind:2.18.9' } } }" >> build.gr...` |
| Hybrid+B | f4d-atifaziz-linqpadless | 2 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/sdk:6.0.428-alpine3.16: failed to resolve source metadata for mcr.microsoft.com/dotnet/sdk:...` |
| Hybrid+B | f4d-bizanc-bizanc-io-core | 1 | unclear | `step: dotnet restore Bizanc.io.Matching.sln` |
| Hybrid+B | f4d-atifaziz-linqpadless | 3 | compile | `step: dotnet pack -c Release src` |
| Hybrid+B | f4d-code4sac-codeforsacramento-org | 1 | unclear | `step: apt-get update && apt-get install -y --no-install-recommends     build-essential     libssl-dev     libyaml-dev     libreadline-dev     zlib1g-dev     ...` |
| Hybrid+B | f4d-code4sac-codeforsacramento-org | 2 | syspkg_other | `step: apt-get update && apt-get upgrade -y --no-install-recommends && apt-get clean && rm -rf /var/lib/apt/lists/*` |
| Hybrid+B | f4d-couchrest-couchrest-model | 1 | syspkg_other | `step: apt-get update && apt-get upgrade -y --no-install-recommends && apt-get clean && rm -rf /var/lib/apt/lists/*` |
| Hybrid+B | f4d-centerforopenscience-cas-overlay | 1 | compile | `step: mvn clean package -P nocheck` |
| Hybrid+B | f4d-centerforopenscience-cas-overlay | 2 | compile | `step: mvn clean package -P nocheck` |
| Hybrid+B | f4d-centerforopenscience-cas-overlay | 3 | compile | `step: mvn clean package -P nocheck` |
| Hybrid+B | f4d-digimarc-corp-whalerator | 1 | lang_deps | `docker build: exit code 1: 115.0 npm error /root/.npm/_logs/2026-11-29T06_59_50_371Z-eresolve-report.txt` |
| Hybrid+B | f4d-couchrest-couchrest-model | 2 | lang_deps | `step: gem update --system &&     gem install bundler -v '>= 2.2.33' --no-document &&     gem install nokogiri -v '>= 1.19.5' --no-document &&     gem install...` |
| Hybrid+B | f4d-digimarc-corp-whalerator | 2 | lang_deps | `docker build: exit code 1: 9.852 npm error /root/.npm/_logs/2026-11-29T07_03_15_691Z-eresolve-report.txt` |
| Hybrid+B | f4d-digimarc-corp-whalerator | 3 | lang_deps | `docker build: exit code 1: 7.860 npm error /root/.npm/_logs/2026-11-29T07_04_51_278Z-eresolve-report.txt` |
| Hybrid+B | f4d-ety001-online-clipboard | 1 | missing_tool | `exit code 127: apk --no-cache add nodejs git &&     cd /app &&     git clone https://github.com/ety001/online-clipboard.git &&     cd online-clipboard &&    ...` |
| Hybrid+B | f4d-dsibilio-rsocket-demo | 1 | unclear | `step: groupadd -r appuser && useradd -r -g appuser appuser && chown -R appuser:appuser /app` |
| Hybrid+B | f4d-eiriktsarpalis-typeshape | 1 | unclear | `build took longer than 10m0s` |
| Hybrid+B | f4d-flix-tech-avro-serde-php | 1 | unclear | `step: apk add --no-cache --virtual .build-deps $PHPIZE_DEPS     && apk add --no-cache --virtual .runtime-deps git libzip-dev     && docker-php-source extract...` |
| Hybrid+B | f4d-flores-moarcats-app | 1 | lang_deps | `step: gem install -v 2.4.22 bundler && bundle install` |
| Hybrid+B | f4d-flores-moarcats-app | 2 | lang_deps | `docker build: exit code 1: 74.37 An error occurred while installing nio4r (2.5.8), and Bundler cannot continue.` |
| Hybrid+B | f4d-flores-moarcats-app | 3 | lang_deps | `step: gem install -v 2.2.33 bundler && bundle install` |
| Hybrid+B | f4d-flix-tech-avro-serde-php | 3 | unclear | `step: apk add --no-cache --virtual .build-deps $PHPIZE_DEPS     && apk add --no-cache --virtual .runtime-deps git libzip-dev     && apk add --no-cache openss...` |
| Hybrid+B | f4d-icemic-search-bakery-moe | 1 | lang_deps | `docker build: exit code 1: 57.88 npm ERR! Failed at the nodejieba@2.4.1 install script.` |
| Hybrid+B | f4d-ideatosrl-idephix | 1 | syspkg_pinned | `step: apk add --no-cache     apk-tools=2.10.7-r0     curl=7.66.0-r4     libcurl=7.66.0-r4     libcrypto1.1=1.1.1k-r0     libssl1.1=1.1.1k-r0     openssl=1.1....` |
| Hybrid+B | f4d-icemic-search-bakery-moe | 2 | lang_deps | `57.30 npm error A complete log of this run can be found in: /root/.npm/_logs/2026-11-29T07_28_13_842Z-debug-0.log` |
| Hybrid+B | f4d-hmbsbige-bilibilimangaautoclockin | 2 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     curl=7.64.0-4+deb10u9     libcurl4=7.64.0-4+deb10u9     libtasn1-6=4.13-3+deb10u1     ...` |
| Hybrid+B | f4d-icemic-search-bakery-moe | 3 | unclear | `step: npm install && npm run client-build && rm -rf node_modules && rm -rf client && npm install --only=prod` |
| Hybrid+B | f4d-jeffreyksmithjr-galapagos-nao | 1 | syspkg_other | `docker build: exit code 1: 1.592 E: The repository 'http://deb.debian.org/debian stretch Release' does no longer have a Release file.` |
| Hybrid+B | f4d-linux-china-mail-catcher | 2 | structure | `#9 ERROR: mkdir /usr/src/app: not a directory` |
| Hybrid+B | f4d-jeffreyksmithjr-galapagos-nao | 2 | lang_deps | `step: mix local.hex --force && mix local.rebar --force` |
| Hybrid+B | f4d-jeffreyksmithjr-galapagos-nao | 3 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends     build-essential=12.2.0-14+deb11u1     git=1:2.39.2-1.1+deb12u1     curl=7.88.1-10+...` |
| Hybrid+B | f4d-robinmonjo-coincoin | 1 | compile | `step: make release` |
| Hybrid+B | f4d-robinmonjo-coincoin | 2 | compile | `step: make release` |
| Hybrid+B | f4d-robinmonjo-coincoin | 3 | compile | `step: make release` |
| Hybrid+B | f4d-wyhaya-updns | 1 | syspkg_other | `step: apt-get update &&     apt-get install -y --no-install-recommends         libc-bin         libc6         libc-gconv-modules-extra         perl-base &&  ...` |
| Hybrid+B | f4d-mixcore-mix-core | 3 | compile | `step: dotnet publish Mix.Cms.Web/Mixcore.csproj -c Release` |
| Hybrid+B | f4d-wyhaya-updns | 3 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends     libc-bin=2.43-2ubuntu2.7     libc-gconv-modules-extra=2.43-2ubuntu2.7     libc6=2....` |
| Hybrid+B | f4d-joseki-jl-joseki-jl | 1 | unclear | `step: julia -e 'using Pkg; Pkg.activate("."); Pkg.instantiate(); Pkg.upgrade(["Zlib_jll", "HTTP"])'` |
| Hybrid+B | f4d-dotenv-linter-dotenv-linter | 2 | compile | `step: cargo build --release  && cargo install --target x86_64-unknown-linux-musl --path dotenv-linter` |
| Hybrid+B | f4d-yixiangling-abp-ng-zorro | 3 | unclear | `step: set -eux;     useradd --create-home --shell /bin/sh nginx;     chown -R nginx:nginx /var/cache/nginx /var/log/nginx /etc/nginx/conf.d /usr/share/nginx/...` |
| Hybrid+B | f4d-joseki-jl-joseki-jl | 3 | unclear | `step: julia -e 'using Pkg; Pkg.activate("."); Pkg.add("Zlib_jll" => "1.3.1+0"); Pkg.add("HTTP" => "2.4.0"); Pkg.instantiate()'` |
| Hybrid+B | f4d-mbraceproject-fspickler | 1 | base_image | `ERROR: failed to build: failed to solve: eiriktsarpalis/dotnet-sdk-mono:3.1.426-buster: failed to resolve source metadata for docker.io/eiriktsarpalis/dotnet...` |
| Hybrid+B | f4d-edgurgel-httparrot | 2 | base_image | `ERROR: failed to build: failed to solve: elixir:1.10.4-alpine3.12: failed to resolve source metadata for docker.io/library/elixir:1.10.4-alpine3.12: docker.i...` |
| Hybrid+B | f4d-wassuphq-wassup | 2 | base_image | `ERROR: failed to build: failed to solve: elixir:1.14.3-alpine3.18: failed to resolve source metadata for docker.io/library/elixir:1.14.3-alpine3.18: docker.i...` |
| Hybrid+B | f4d-poeticoding-phoenix-chat-example | 1 | lang_deps | `step: mix local.hex --force &&  mix local.rebar --force &&     mix do deps.get, deps.compile &&     mix do compile, phx.digest` |
| Hybrid+B | f4d-poeticoding-phoenix-chat-example | 2 | structure | `ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::02vdfnjdefc9hc7z30kbs0ud...` |
| Hybrid+B | f4d-poeticoding-phoenix-chat-example | 3 | lang_deps | `step: mix local.hex --force &&  mix local.rebar --force &&     mix do deps.get, deps.compile &&     mix do compile, phx.digest` |
| Hybrid+B | f4d-izelnakri-paper-trail | 1 | syspkg_other | `docker build: exit code 1: 0.585 ERROR: unable to select packages:` |
| Hybrid+B | f4d-izelnakri-paper-trail | 2 | lang_deps | `step: mix deps.get && MIX_ENV=test mix deps.compile &&   MIX_ENV=$MIX_ENV mix deps.compile` |
| Hybrid+B | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 1 | missing_tool | `docker build: exit code 1: 0.065 /bin/sh: line 1: microdnf: command not found` |
| Hybrid+B | f4d-izelnakri-paper-trail | 3 | lang_deps | `step: echo "y" \| mix local.hex --if-missing && echo "y" \| mix local.rebar --if-missing` |
| Hybrid+B | f4d-saltside-thrifter | 1 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-cache &&     rm -rf /var/lib/apt/lists/*` |
| Hybrid+B | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 2 | missing_tool | `docker build: exit code 1: 0.068 /bin/sh: line 1: microdnf: command not found` |
| Hybrid+B | f4d-mschwartau-keycloak-custom-protocol-mapper-example | 3 | missing_tool | `docker build: exit code 1: 0.076 /bin/sh: line 1: microdnf: command not found` |
| Hybrid+B | f4d-saltside-thrifter | 2 | lang_deps | `step: bundle install -j $(nproc)` |
| Hybrid+B | f4d-saltside-thrifter | 3 | lang_deps | `step: bundle install -j $(nproc) --no-cache` |
| Hybrid+B | f4d-realestate-com-au-akamai-rspec | 2 | lang_deps | `step: bundle install --without development test --jobs 4` |
| Hybrid+B | f4d-elixir-waffle-waffle-ecto | 1 | lang_deps | `step: mix deps.get && mix deps.compile` |
| Hybrid+B | f4d-realestate-com-au-akamai-rspec | 3 | lang_deps | `step: bundle install` |
| Hybrid+B | f4d-elixir-waffle-waffle-ecto | 2 | lang_deps | `step: mix local.hex --force &&     mix local.rebar --force &&     mix deps.get &&     mix deps.compile` |
| Hybrid+B | f4d-elixir-waffle-waffle-ecto | 3 | lang_deps | `step: mix deps.get && mix deps.compile` |
| Hybrid+B | f4d-kevoree-kevoree | 3 | syspkg_pinned | `step: apk add --no-cache     curl=7.66.0-r5     libcurl=7.66.0-r5     sqlite-libs=3.28.0-r3     musl=1.1.20-r6     musl-utils=1.1.20-r6     freetype=2.9.1-r3...` |
| Hybrid+B | f4d-ropensci-fishbaseapi | 1 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     libwebp-dev=0.6.1-2+deb10u3     libwebp6=0.6.1-2+deb10u3     libwebpdemux2=0.6.1-2+deb...` |
| Hybrid+B | f4d-testlinkopensourcetrms-testlink-code | 1 | unclear | `build took longer than 10m0s` |
| Hybrid+B | f4d-ropensci-fishbaseapi | 3 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     apt-get clean &&     rm -rf /var/lib/apt/lists/*` |
| Hybrid+B | f4d-zachsaw-binaron-serializer | 1 | compile | `step: if [ -f "Binaron.Serializer.sln" ]; then dotnet test -c Release -v n && dotnet publish -c Release; fi` |
| Hybrid+B | f4d-zachsaw-binaron-serializer | 2 | unclear | `step: dotnet test -c Release -v n` |
| Hybrid+B | f4d-zachsaw-binaron-serializer | 3 | unclear | `step: dotnet test -c Release -v n` |
| Hybrid+B | f4d-vmware-wavefront-adapter-for-istio | 1 | unclear | `step: tdnf --no-cache install -y openssl-1.0.2ze-2.ph2.x86_64 &&     useradd -r -s /sbin/nologin wavefront` |
| Hybrid+B | f4d-vmware-wavefront-adapter-for-istio | 2 | unclear | `step: tdnf --refresh --no-cache install -y wget tar gzip git &&     wget -P /tmp -q https://dl.google.com/go/go1.12.1.linux-amd64.tar.gz &&     tar -C /usr/l...` |
| Hybrid+B | f4d-vmware-wavefront-adapter-for-istio | 3 | missing_tool | `docker build: exit code 1: 0.061 /bin/sh: groupadd: command not found` |
| Hybrid+B | f4d-cumulusrdf-cumulusrdf | 1 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends         curl=7.38.0-4+deb8u16         libcurl3=7.38.0-4+deb8u16         libcurl3-gnutl...` |
| Hybrid+B | f4d-troessner-reek | 3 | unclear | `ERROR: failed to build: failed to solve: VOLUME specified can not be an empty string` |
| Hybrid+B | f4d-azure-azure-relay-bridge | 1 | compile | `step: dotnet publish azbridge.csproj -c Release -f net6.0 -p:SelfContained=false -r ubuntu-x64  -p:PublishTrimmed=false -o /app` |
| Hybrid+B | f4d-tdtds-amazon-auth-proxy | 1 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     apt-get install -y --no-install-recommends     imagemagick     libmagickwand-6....` |
| Hybrid+B | f4d-azure-azure-relay-bridge | 3 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/runtime:6.0.36-alpine: failed to resolve source metadata for mcr.microsoft.com/dotnet/runti...` |
| Hybrid+B | f4d-tdtds-amazon-auth-proxy | 2 | syspkg_other | `step: apt-get update && apt-get install -y --no-install-recommends     build-essential     libpq-dev     pkg-config     && rm -rf /var/lib/apt/lists/*` |
| Hybrid+B | f4d-rnzsgh-eks-workshop-sample-api-service-go | 1 | compile | `step: CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .` |
| Hybrid+B | f4d-cumulusrdf-cumulusrdf | 3 | syspkg_pinned | `step: sed -i 's\|http://deb.debian.org/debian\|http://archive.debian.org/debian\|g; s\|http://security.debian.org/debian-security\|http://archive.debian.org/...` |
| Hybrid+B | f4d-rnzsgh-eks-workshop-sample-api-service-go | 2 | compile | `step: CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .` |
| Hybrid+B | f4d-rnzsgh-eks-workshop-sample-api-service-go | 3 | compile | `step: CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .` |
| Hybrid+B | f4d-pzread-judge | 1 | unclear | `step: cd judge &&     python3 -m pip install --no-cache-dir     PyYAML==5.4     certifi==2026.10.18     tornado==6.6.1     urllib3==2.8.0     Pygments==2.20....` |
| Hybrid+B | f4d-stripe-example-terminal-backend | 1 | lang_deps | `step: bundle install` |
| Hybrid+B | f4d-stripe-example-terminal-backend | 2 | lang_deps | `step: bundle install --deployment --without development test &&     rm -rf ~/.bundle /var/cache/apk/*` |
| Hybrid+B | f4d-pzread-judge | 2 | unclear | `step: apt-get update && apt-get install -y python3-pip &&     pip3 install --upgrade     "PyYAML>=5.4"     "certifi>=2026.10.18"     "tornado>=6.6.1"     "ur...` |
| Hybrid+B | f4d-stripe-example-terminal-backend | 3 | lang_deps | `step: bundle install` |
| Hybrid+B | f4d-getnelson-slipway | 1 | unclear | `step: ./install-slipway` |
| Hybrid+B | f4d-unleash-unleash-client-dotnet | 1 | base_image | `ERROR: failed to build: failed to solve: mcr.microsoft.com/dotnet/aspnet:3.0: failed to resolve source metadata for mcr.microsoft.com/dotnet/aspnet:3.0: mcr....` |
| Hybrid+B | f4d-pzread-judge | 3 | unclear | `step: cd judge &&     pip3 install --upgrade     "PyYAML>=5.4"     "certifi>=2026.10.18"     "tornado>=6.6.1"     "urllib3>=2.8.0"     "Pygments>=2.20.0"    ...` |
| Hybrid+B | f4d-getnelson-slipway | 3 | base_image | `ERROR: failed to build: failed to solve: gcr.io/distroless/cc:1.58.0: failed to resolve source metadata for gcr.io/distroless/cc:1.58.0: gcr.io/distroless/cc...` |
| Hybrid+B | f4d-driftphp-skeleton | 2 | lang_deps | `step: composer install -n --prefer-dist --no-dev --no-suggest &&     composer dump-autoload -n --no-dev --optimize` |
| Hybrid+B | f4d-menezes-ssz-feature-express | 3 | lang_deps | `docker build: exit code 1: 0.947 npm error` |
| Hybrid+B | f4d-driftphp-skeleton | 3 | lang_deps | `step: composer install -n --prefer-dist --no-dev --no-suggest &&     composer dump-autoload -n --no-dev --optimize` |
| Hybrid+B | f4d-geminabox-geminabox | 1 | structure | `#8 ERROR: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::ugl7xzc36c3lwekesb6b3fmkv: "/Gemfile.lock": not found` |
| Hybrid+B | f4d-geminabox-geminabox | 2 | structure | `#9 ERROR: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::jx7jn2s8tjkdezqftdcif8pod: "/Gemfile.lock": not found` |
| Hybrid+B | f4d-geminabox-geminabox | 3 | structure | `#8 ERROR: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::oj1skxk0o49ojkcyvyesezf71: "/Gemfile.lock": not found` |
| Hybrid+B | f4d-thecreazy-chiccocoin | 1 | lang_deps | `docker build: exit code 1: 1.159 npm error enoent` |
| Hybrid+B | f4d-thecreazy-chiccocoin | 3 | unclear | `step: mkdir -p /entrypoint && chown -R appuser:appgroup /entrypoint` |
| Hybrid+B | f4d-gbolo-aws-power-toggle | 3 | unclear | `step: apk add --no-cache make git &&     make frontend` |
| Hybrid+B | f4d-errbit-errbit | 1 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| Hybrid+B | f4d-errbit-errbit | 2 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| Hybrid+B | f4d-aiursoftweb-tracer | 3 | compile | `step: dotnet add --package System.Drawing.Common --version 4.7.2 &&     dotnet add --package Microsoft.Data.SqlClient --version 5.1.3 &&     dotnet add --pac...` |
| Hybrid+B | f4d-kmlucy-docker-assistant-relay | 2 | lang_deps | `12.48 npm error A complete log of this run can be found in: /root/.npm/_logs/2026-11-29T13_30_18_882Z-debug-0.log` |
| Hybrid+B | f4d-errbit-errbit | 3 | unclear | `step: apk add --no-cache --virtual build-dependencies build-base   && bundle config build.nokogiri --use-system-libraries   && bundle config set without 'tes...` |
| Hybrid+B | f4d-chloerei-alipay-demo | 1 | lang_deps | `step: bundle install --jobs 4 --retry 3` |
| Hybrid+B | f4d-malaohu-php-yahei-tz | 1 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     rm -rf /var/lib/apt/lists/*` |
| Hybrid+B | f4d-c4urself-bump2version | 1 | unclear | `build took longer than 10m0s` |
| Hybrid+B | f4d-chloerei-alipay-demo | 2 | lang_deps | `step: gem install bundler -v '2.2.33' &&     bundle config set --local path 'vendor/bundle' &&     bundle install --jobs 4 --retry 3` |
| Hybrid+B | f4d-malaohu-php-yahei-tz | 2 | syspkg_other | `step: apt-get update && apt-get upgrade -y && apt-get clean && rm -rf /var/lib/apt/lists/*` |
| Hybrid+B | f4d-chloerei-alipay-demo | 3 | lang_deps | `step: bundle install --no-cache` |
| Hybrid+B | f4d-malaohu-php-yahei-tz | 3 | syspkg_other | `step: apt-get update &&     apt-get upgrade -y --no-install-recommends &&     apt-get clean &&     rm -rf /var/lib/apt/lists/*` |
| Hybrid+B | f4d-snatch-dev-ntrada | 2 | unclear | `ERROR: failed to build: failed to solve: circular dependency detected on stage: build` |
| Hybrid+B | f4d-phpdave11-php-survey-builder | 1 | syspkg_other | `docker build: exit code 1: 6.942 E: Failed to fetch http://deb.debian.org/debian-security/pool/updates/main/g/glib2.0/libglib2.0-0_2.66.8-1%2bdeb11u8_amd64.d...` |
| Hybrid+B | f4d-phpdave11-php-survey-builder | 2 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends         apache2=2.4.67-1~deb11u3         apache2-bin=2.4.67-1~deb11u3         apache2-...` |
| Hybrid+B | f4d-steffendx-gonorth | 3 | unclear | `step: dotnet add package Scriban --version 7.2.2 &&     dotnet add package SixLabors.ImageSharp --version 4.1.2 &&     dotnet add package MongoDB.Driver --ve...` |
| Hybrid+B | f4d-phpdave11-php-survey-builder | 3 | syspkg_other | `docker build: exit code 1: 5.625 E: Failed to fetch http://deb.debian.org/debian-security/pool/updates/main/libs/libsodium/libsodium23_1.0.18-1%2bdeb11u1_amd...` |
| Hybrid+B | f4d-gigas002-gtiff2tiles | 3 | compile | `step: dotnet publish GTiff2Tiles.Console/GTiff2Tiles.Console.csproj -c Release -o /app -r linux-x64 --self-contained false --no-restore` |
| Hybrid+B | f4d-serebrov-emoji-mart-vue | 2 | syspkg_pinned | `step: apt-get update && apt-get install -y --no-install-recommends     libpython2.7-minimal=2.7.16-2+deb10u4     libpython2.7-stdlib=2.7.16-2+deb10u4     pyt...` |
| Hybrid+B | f4d-serebrov-emoji-mart-vue | 3 | lang_deps | `docker build: exit code 1: 2.246 npm ERR! code EINVALIDTAGNAME` |
| Hybrid+B | f4d-hanhan1978-docker-laravel54-skelton | 3 | lang_deps | `step: composer update     laravel/framework:13.27.0     symfony/http-foundation:6.4.0     symfony/process:5.4.51     swiftmailer/swiftmailer:6.2.5     symfon...` |
| Hybrid+B | f4d-nabeelio-phpvms | 2 | lang_deps | `step: composer install     --no-dev     --ignore-platform-reqs     --no-interaction     --no-plugins     --no-scripts     --prefer-dist &&     composer clear...` |
| Hybrid+B | f4d-nazar-pc-docker-phpmyadmin | 1 | unclear | `step: PHPMYADMIN_VERSION=5.0.2 &&  apt-get update &&  apt-get install -y --no-install-recommends   libbz2-dev   zlib1g-dev   libzip-dev  &&  apt-get upgrade ...` |
| Hybrid+B | f4d-nazar-pc-docker-phpmyadmin | 2 | syspkg_other | `step: apt-get update &&  apt-get upgrade -y --no-install-recommends &&  apt-get clean &&  rm -rf /var/lib/apt/lists/*` |
| Hybrid+B | f4d-dmstr-docker-yii2-app | 1 | syspkg_pinned | `step: apt-get update &&     apt-get install -y --no-install-recommends     imagemagick-6-common=8:6.9.11.60+dfsg-1.3+deb11u16     libmagickcore-6.q16-6=8:6.9...` |
| Hybrid+B | f4d-dmstr-docker-yii2-app | 2 | lang_deps | `step: composer require yiisoft/yii2:2.0.55 jquery:3.5.0 --no-interaction --prefer-dist --optimize-autoloader --no-dev &&     composer install --prefer-dist -...` |
| Hybrid+B | f4d-l3m0n-ctf-tools | 1 | syspkg_other | `docker build: exit code 1: 0.485 E: Package 'autoconf' has no installation candidate` |
| Hybrid+B | f4d-l3m0n-ctf-tools | 2 | lang_deps | `step: set -eux;     pip3 install --no-cache-dir --upgrade pip setuptools` |
| Hybrid+B | f4d-onfido-k8s-rabbit-pod-autoscaler | 1 | syspkg_other | `step: apk add --no-cache --update curl bash jq bc     && rm -rf /var/cache/apk/*     && curl -O https://storage.googleapis.com/kubernetes-release/release/v1....` |
| Hybrid+B | f4d-l3m0n-ctf-tools | 3 | lang_deps | `step: echo "ctf ALL=NOPASSWD: ALL" > /etc/sudoers.d/ctf &&     python3 -m pip install --upgrade pip setuptools` |
| Hybrid+B | f4d-docker-hub-frolvlad-docker-alpine-python3 | 1 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 &&     if [ ! -e /usr/bin/python ]; then ln -sf python3 /usr/bin/python ; fi &&      ...` |
| Hybrid+B | f4d-docker-hub-frolvlad-docker-alpine-python3 | 2 | unclear | `step: echo "**** install Python ****" &&     apk add --no-cache python3 &&     if [ ! -e /usr/bin/python ]; then ln -sf python3 /usr/bin/python ; fi &&      ...` |
| Hybrid+B | f4d-docker-hub-frolvlad-docker-alpine-python3 | 3 | syspkg_pinned | `step: echo "**** install Python ****" &&     apk add --no-cache         python3         python3-pip         python3-setuptools=84.1.0-r0         libcrypto3=3...` |
| Hybrid+B | f4d-xaljer-docker-kodexplorer | 2 | unclear | `step: set -x   && apk add --no-cache --update         freetype libpng libjpeg-turbo         freetype-dev libpng-dev libjpeg-turbo-dev   && docker-php-ext-con...` |
| Hybrid+B | f4d-dwimberger-ldap-ad-it | 1 | base_image | `ERROR: failed to build: failed to solve: openjdk:8u382-jre-alpine: failed to resolve source metadata for docker.io/library/openjdk:8u382-jre-alpine: docker.i...` |
| Hybrid+B | f4d-dwimberger-ldap-ad-it | 2 | base_image | `ERROR: failed to build: failed to solve: openjdk:8u412-jre-alpine: failed to resolve source metadata for docker.io/library/openjdk:8u412-jre-alpine: docker.i...` |
| Hybrid+B | f4d-idoop-docker-apollo | 1 | syspkg_pinned | `step: apk add --no-cache     curl=7.66.0-r5     libcurl=7.66.0-r5     sqlite-libs=3.28.0-r3     musl=1.1.20-r6     musl-utils=1.1.20-r6     freetype=2.9.1-r3...` |
