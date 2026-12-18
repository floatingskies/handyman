#!/bin/sh
# One-line installer for handyman.
# Usage: sh install.sh   (installs to ~/.local/bin)
#        PREFIX=/usr/local sh install.sh
set -eu
umask 022

REPO="floatingskies/handyman"
BIN="handyman"
VERSION="1.0.0"
GO="${GO:-go}"
PREFIX="${PREFIX:-$HOME/.local}"
BINDIR="${BINDIR:-$PREFIX/bin}"

die() {
    printf '%s: %s\n' "$BIN" "$1" >&2
    exit 1
}

command -v "$GO" >/dev/null 2>&1 || die "Go is not installed. Install Go 1.24.2 or newer first"
command -v tar >/dev/null 2>&1 || die "tar is not installed"

tmp="$(mktemp -d 2>/dev/null || mktemp -d -t "$BIN")"
trap 'rm -rf "$tmp"' EXIT INT TERM

src="$tmp/src.tar.gz"
if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
    gh api "repos/$REPO/tarball/main" >"$src" 2>/dev/null || die "could not download $REPO with gh"
else
    command -v curl >/dev/null 2>&1 || die "gh or curl is required"
    curl --proto '=https' --tlsv1.2 -fsSL "https://github.com/$REPO/archive/refs/heads/main.tar.gz" -o "$src" ||
        die "could not download $REPO. If the repository is private, run: gh auth login"
fi
[ -s "$src" ] || die "downloaded source is empty"

mkdir -p "$tmp/build"
tar -xzf "$src" -C "$tmp/build" || die "could not unpack the source"
cd "$tmp/build"/*/ || die "could not enter the source directory"

CGO_ENABLED=0 "$GO" build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$tmp/$BIN" "./cmd/$BIN" || die "build failed"
mkdir -p "$BINDIR"
if command -v install >/dev/null 2>&1; then
    install -m 755 "$tmp/$BIN" "$BINDIR/$BIN" || die "could not write to $BINDIR"
else
    cp "$tmp/$BIN" "$BINDIR/$BIN" && chmod 755 "$BINDIR/$BIN" || die "could not write to $BINDIR"
fi

printf '%s %s: installed to %s\n' "$BIN" "$VERSION" "$BINDIR/$BIN"
case ":$PATH:" in
*":$BINDIR:"*) ;;
*) printf 'Add %s to PATH:\n  export PATH="%s:$PATH"\n' "$BINDIR" "$BINDIR" ;;
esac
