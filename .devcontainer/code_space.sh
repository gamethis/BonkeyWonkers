#!/bin/bash

DEBIAN_FRONTEND=noninteractive
sudo apt-get update
sudo apt-get install -y --no-install-recommends apt-utils dialog dnsutils httpie wget unzip curl jq bc
DEBIAN_FRONTEND=dialog

# Install the assessment branch-guard hook (returns candidates to `main`).
REPO_ROOT="$(git rev-parse --show-toplevel 2>/dev/null || echo /workspaces/BonkeyWonkers)"
if [ -f "$REPO_ROOT/.devcontainer/git-hooks/post-checkout" ] && [ -d "$REPO_ROOT/.git/hooks" ]; then
  echo "Installing assessment branch-guard git hook"
  install -m 0755 "$REPO_ROOT/.devcontainer/git-hooks/post-checkout" "$REPO_ROOT/.git/hooks/post-checkout"
fi

function getLatestVersion() {

  LATEST_ARR=($(wget -q -O- https://api.github.com/repos/hashicorp/terraform/releases 2> /dev/null | awk '/tag_name/ { print $2 }' | cut -d '"' -f 2 | cut -d 'v' -f 2 | sort -V -r))

  for ver in "${LATEST_ARR[@]}"; do
    if [[ ! $ver =~ beta ]] && [[ ! $ver =~ rc ]] && [[ ! $ver =~ alpha ]]; then
      LATEST="$ver"
      break
    fi
  done
  echo -n "$LATEST"
}

function getLatestRepoVersion() {
  REPO=$1  #frrouting/frr
  DESIRED_VERSION=$2
  LATEST_ARR=($(wget -q -O- https://api.github.com/repos/${REPO}/releases 2> /dev/null | awk '/tag_name/ { print $2 }' | cut -d '"' -f 2 | cut -d 'v' -f 2 | sort -V -r))
  for ver in "${LATEST_ARR[@]}"; do
    if [[ -n "${DESIRED_VERSION}" ]]; then
      if [[ $ver =~ $DESIRED_VERSION ]] && [[ ! $ver =~ beta ]] && [[ ! $ver =~ rc ]] && [[ ! $ver =~ alpha ]] ; then
        LATEST="$ver"
        break
      fi
    else
      if [[ ! $ver =~ beta ]] && [[ ! $ver =~ rc ]] && [[ ! $ver =~ alpha ]] ; then
        LATEST="$ver"
        break
      fi
    fi
  done
  echo -n "$LATEST"
}

echo "Installing tools and dependencies"
echo "========================="

echo "Set execute permissions on exercise start scripts"
chmod +x "$REPO_ROOT"/exercise{4,5,10}/start.sh
echo "Done."
echo "========================="

echo "install pre-commit"
pip install pre-commit
pre-commit install
echo "Done install pre-commit."
echo "========================="

echo "Install tflint"
TFLINT_VERSION="0.50.0"
INSTALL_PATH="/usr/local/bin"
platform=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m)
if [ "$arch" == "x86_64" ]; then
            arch="amd64"
        fi
filename="tflint_${platform}_${arch}.zip"
curl -s -LO "https://github.com/terraform-linters/tflint/releases/download/v${TFLINT_VERSION}/${filename}"
sudo unzip -o  $filename -d "${INSTALL_PATH}"

echo "Done installing tflint"
echo "========================="

echo "run pre-commit"
pre-commit run --all-files
echo "Done running pre-commit"
echo "========================="

echo "Pull common Docker base images"
docker pull dahicks/sample:latest
docker pull j0hnewhitley/docker-stress:v0.0.1
echo "Done pulling Docker images"
echo "========================="

echo "Install hvac (Vault Python client for exercise 5)"
pip install hvac
echo "Done installing hvac"
echo "========================="


echo "Install tfupdate"
sudo go install github.com/minamijoyo/tfupdate@latest
tfupdate --version
echo "Done installing tfupdate"
echo "========================="

echo "Pre-build exercise 15 (warms the Go build cache; stdlib only, no downloads)"
# Compiling the tests with -race (running none) also warms the race-detector
# build, so the candidate's first `go test -race` is fast.
(cd "$REPO_ROOT/exercise15" && go version && go build ./... && go vet ./... \
  && go test -race -count=1 -run '^$' ./...)
echo "Done pre-building exercise 15"
echo "========================="

echo "Install Ansible Galaxy collections"
ansible-galaxy collection install -r "$REPO_ROOT/requirements.yaml"
echo "Done installing Ansible Galaxy collections"
echo "========================="

echo "Install ACT"
cd "$REPO_ROOT/exercise7"

act --version
echo "Done installing ACT"
echo "==========="


# Start Minikube
echo "Starting Minikube"
minikube start --driver=docker --memory=6144 --cpus=2
minikube status
echo "Minikube Started"
minikube dashboard &
echo "==========="

echo ""
echo "============================================================"
echo "  Codespace setup complete."
echo "  Common tools installed. To start a specific exercise:"
echo "    exercise4:  cd exercise4  && ./start.sh"
echo "    exercise5:  cd exercise5  && ./start.sh"
echo "    exercise10: cd exercise10 && ./start.sh"
echo "    exercise15: cd exercise15 && go test ./...  (see its README)"
echo "============================================================"
echo ""

echo "cd $REPO_ROOT"
