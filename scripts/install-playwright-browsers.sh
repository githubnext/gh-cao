#!/usr/bin/env bash
# Installs Playwright browsers and their Ubuntu packages on a GitHub-hosted runner.
# Usage, from a directory with Playwright installed: install-playwright-browsers.sh chromium [webkit]
set -euo pipefail

# CI never installs from Google's Chrome repository, and its index intermittently
# fails checksum verification, which breaks `apt-get update`.
sudo rm -f /etc/apt/sources.list.d/google-chrome.list /etc/apt/sources.list.d/google-chrome.sources

# Runs as root so that `timeout` can also stop apt-get.
install_packages() {
  sudo env "PATH=$PATH" "$@" npx --no-install playwright install-deps "${browsers[@]}"
}

browsers=("$@")
# The runner's Azure mirror sometimes slows to a crawl without failing, so apt never
# falls back by itself. A healthy install takes under a minute.
if ! install_packages timeout --kill-after=10s "${PLAYWRIGHT_DEPS_TIMEOUT:-4m}"; then
  echo "::warning::Browser package install failed or stalled; retrying without the Azure mirror."
  sudo sed -i '/azure\.archive\.ubuntu\.com/d' /etc/apt/apt-mirrors.txt
  sudo dpkg --configure -a
  install_packages
fi
npx --no-install playwright install "${browsers[@]}"
