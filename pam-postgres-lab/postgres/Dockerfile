FROM postgres:18.7-bookworm

USER root

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
        build-essential \
        libpam0g-dev \
        libpam-modules \
        libreadline-dev \
        zlib1g-dev \
        flex \
        bison \
        libssl-dev \
        libicu-dev \
        wget \
        ca-certificates && \
    rm -rf /var/lib/apt/lists/*

ARG PG_VERSION=18.7

WORKDIR /usr/src

RUN wget https://ftp.postgresql.org/pub/source/v${PG_VERSION}/postgresql-${PG_VERSION}.tar.gz && \
    tar -xzf postgresql-${PG_VERSION}.tar.gz

WORKDIR /usr/src/postgresql-${PG_VERSION}

RUN ./configure \
    --prefix=/usr/local/pgsql-pam \
    --with-pam \
    --with-openssl \
    --with-icu && \
    make -j2 && \
    make install

ENV PATH="/usr/local/pgsql-pam/bin:${PATH}"

# Create Linux service account
RUN useradd -m -s /bin/bash svc_reporting && \
    echo 'svc_reporting:LabPass123!' | chpasswd

# LAB ONLY: Allow postgres process to read shadow hashes
RUN chgrp postgres /etc/shadow && \
    chmod 640 /etc/shadow

COPY postgresql.pam /etc/pam.d/postgresql
COPY pg_hba.conf /etc/postgresql/pg_hba.conf

RUN chmod 644 /etc/pam.d/postgresql \
    /etc/postgresql/pg_hba.conf

USER postgres

CMD ["postgres", "-D", "/var/lib/postgresql/data", \
     "-c", "hba_file=/etc/postgresql/pg_hba.conf", \
     "-c", "listen_addresses=*"]