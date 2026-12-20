# Build environment for the DAQ Raspberry Pi image: Packer with the ARM
# builder plugin, Ansible, and the disk tools the plugin calls.
# Build from areas/infra/daq-raspi-deploy:
#   docker build --file packer/Dockerfile --tag daq-raspi-image-builder .
FROM ubuntu:24.04

ARG PACKER_VERSION=1.16.3
ARG BUILDER_ARM_VERSION=1.1.7

# Disk tools follow the builder plugin's own image (docker/Dockerfile upstream).
# qemu-user-static provides the ARM interpreter the plugin copies into the chroot;
# qemu-utils provides qemu-img, which grows the image.
RUN apt-get update \
    && apt-get install --yes --no-install-recommends \
        ca-certificates \
        curl \
        dosfstools \
        e2fsprogs \
        fdisk \
        gdisk \
        kpartx \
        libarchive-tools \
        parted \
        psmisc \
        qemu-user-static \
        qemu-utils \
        unzip \
        xz-utils \
    && rm -rf /var/lib/apt/lists/*

RUN arch="$(dpkg --print-architecture)" \
    && cd /tmp \
    && curl --fail --silent --show-error --location --remote-name \
        "https://releases.hashicorp.com/packer/${PACKER_VERSION}/packer_${PACKER_VERSION}_linux_${arch}.zip" \
    && curl --fail --silent --show-error --location \
        "https://releases.hashicorp.com/packer/${PACKER_VERSION}/packer_${PACKER_VERSION}_SHA256SUMS" \
        | grep "_linux_${arch}.zip\$" | sha256sum --check \
    && unzip "packer_${PACKER_VERSION}_linux_${arch}.zip" -d /usr/local/bin \
    && rm "packer_${PACKER_VERSION}_linux_${arch}.zip"

# `packer init` cannot install this release: its binary reports version 1.1.0,
# so install the downloaded binary directly, as the plugin's own image does.
ENV PACKER_PLUGIN_PATH=/opt/packer-plugins
RUN arch="$(dpkg --print-architecture)" \
    && release="https://github.com/mkaczanowski/packer-plugin-builder-arm/releases/download/v${BUILDER_ARM_VERSION}" \
    && archive="packer-plugin-builder-arm_v${BUILDER_ARM_VERSION}_x5.0_linux_${arch}.zip" \
    && cd /tmp \
    && curl --fail --silent --show-error --location --remote-name "${release}/${archive}" \
    && curl --fail --silent --show-error --location \
        "${release}/packer-plugin-builder-arm_v${BUILDER_ARM_VERSION}_SHA256SUMS" \
        | grep " ${archive}\$" | sha256sum --check \
    && unzip "${archive}" -d builder-arm \
    && packer plugins install --path builder-arm/packer-plugin-builder-arm_* github.com/mkaczanowski/arm \
    && rm -r "${archive}" builder-arm

COPY --from=ghcr.io/astral-sh/uv:0.14.0 /uv /uvx /usr/local/bin/

# Keep Python, the virtual environment, and collections out of /build, which
# is the source folder mounted from the host.
ENV UV_PYTHON_INSTALL_DIR=/opt/uv-python \
    UV_PROJECT_ENVIRONMENT=/opt/venv \
    ANSIBLE_COLLECTIONS_PATH=/opt/ansible-collections \
    PATH=/opt/venv/bin:$PATH

WORKDIR /build
COPY .python-version pyproject.toml uv.lock requirements.yml ./
RUN uv sync --locked \
    && ansible-galaxy collection install --requirements-file requirements.yml
