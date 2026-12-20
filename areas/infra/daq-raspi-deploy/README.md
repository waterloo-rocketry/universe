# DAQ Raspberry Pi Deployment

An Ansible deployment for the Raspberry Pi that runs the
[Omnibus](https://github.com/waterloorocketry/omnibus) DAQ stack during system
tests and launch operations.

## What it configures

- NetworkManager, including a DHCP wired connection and the `UniversityOfWaterloo`
  Wi-Fi network.
- Chrony as the local NTP server for `192.168.0.0/24`.
- System package upgrades, Git, and `uv`.
- Docker Engine, Buildx, and the Compose plugin from Docker's Debian ARM64
  repository.
- The Omnibus server, sources, WebSocket services, DAQMS, and Parsley CAN
  sources through Docker Compose.
- code-server on port `9443`.
- Tailscale, using an authentication key provided by `TAILSCALE_KEY`.

## Prerequisites

- A Raspberry Pi running 64-bit Raspberry Pi OS/Debian with SSH access.
- A control machine with Python 3.13+ and [uv](https://docs.astral.sh/uv/).
- An inventory configured for the target. The included `inventory.yml` targets
  `daq.local` as the `daq` user.
- A Tailscale authentication key exported in the shell that runs the playbook:

  ```sh
  export TAILSCALE_KEY=<tailscale-auth-key>
  ```

Install the Python dependencies and required Ansible collections before the
first deployment:

```sh
uv sync
uv run ansible-galaxy collection install -r requirements.yml
```

## First-boot configuration

For a fresh Raspberry Pi OS image, copy the files in `cloud-init/` to the
image's boot partition before starting the Raspberry Pi.

## Deployment

```sh
uv run ansible-playbook -i inventory.yml -K -k main.yml
```

The deployment may reboot the target after a Docker package change.

`main.yml` runs two playbooks in order:

- `build.yml` installs packages and writes configuration and Compose files. It
  does not need the services to run.
- `runtime.yml` starts Docker, Tailscale, and the containers, and saves the
  Omnibus images to disk. It needs the booted Raspberry Pi.

Run `runtime.yml` alone to restart the containers without reinstalling:

```sh
uv run ansible-playbook -i inventory.yml -K -k runtime.yml
```

## Disk image

`packer/daq-raspi.pkr.hcl` builds a Raspberry Pi OS image with `build.yml`
already applied. Packer opens the image in a chroot, and Ansible configures it
through its `community.general.chroot` connection with `image_build=true`. The
cloud-init files are copied to the boot partition. Flash the image, boot the
Raspberry Pi, and then run `runtime.yml` to start the services.

The build runs in a container that has Packer, the
[ARM builder plugin](https://github.com/mkaczanowski/packer-plugin-builder-arm),
and Ansible. From this folder:

```sh
docker build --file packer/Dockerfile --tag daq-raspi-image-builder .
docker run --rm --privileged --volume /dev:/dev --volume "$PWD:/build" daq-raspi-image-builder \
  packer build -var-file=packer/raspios.pkrvars.hcl packer
```

The container is privileged because the builder attaches the image to loop
devices and mounts it. The result is `daq-raspi.img`. On an x86-64 host,
register ARM emulation once before the build:

```sh
docker run --rm --privileged tonistiigi/binfmt --install arm64
```

`packer/raspios.pkrvars.hcl` pins the Raspberry Pi OS release. When you change
it, also check the partition table in `packer/daq-raspi.pkr.hcl`.

### Releases

The `DAQ Raspberry Pi image` workflow builds the image for every pull request
that changes this folder and keeps it as a workflow artifact for 7 days.
Publishing a GitHub release tagged `daq-raspi-deploy-vX.Y.Z` builds the image
and attaches `daq-raspi-deploy-vX.Y.Z.img.xz` and its `.sha256` file to the
release.

## Helpers

- Remove Tailscale, including its package, service, repository, and local state:

  ```sh
  uv run ansible-playbook -i inventory.yml -K -k helpers/remove-tailscale.yml
  ```
