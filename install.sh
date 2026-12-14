#!/bin/sh
# One-line installer for services.
# Usage: sh install.sh   (installs to ~/.local/bin)
#        PREFIX=/usr/local sh install.sh
set -eu

REPO="floatingskies/services"
BIN="services"
PREFIX="${PREFIX:-$HOME/.local}"
BINDIR="${BINDIR:-$PREFIX/bin}"

die() {
    printf '%s: %s\n' "$BIN" "$1" >&2
    exit 1
}

command -v go >/dev/null 2>&1 || die "Go is not installed. Install it first: sudo pacman -S go"
command -v tar >/dev/null 2>&1 || die "tar is not installed"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

src="$tmp/src.tar.gz"
if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
    gh api "repos/$REPO/tarball/main" >"$src" 2>/dev/null || die "could not download $REPO with gh"
else
    command -v curl >/dev/null 2>&1 || die "gh or curl is required"
    curl -fsSL "https://github.com/$REPO/archive/refs/heads/main.tar.gz" -o "$src" ||
        die "could not download $REPO. If the repository is private, run: gh auth login"
fi

mkdir -p "$tmp/build"
tar -xzf "$src" -C "$tmp/build" || die "could not unpack the source"
cd "$tmp/build"/*/ || die "could not enter the source directory"

CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$tmp/$BIN" "./cmd/$BIN" || die "build failed"
mkdir -p "$BINDIR"
install -m 755 "$tmp/$BIN" "$BINDIR/$BIN" || die "could not write to $BINDIR"

printf '%s: installed to %s\n' "$BIN" "$BINDIR/$BIN"
case ":$PATH:" in
*":$BINDIR:"*) ;;
*) printf 'Add %s to PATH:\n  export PATH="%s:$PATH"\n' "$BINDIR" "$BINDIR" ;;
esac
