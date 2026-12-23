#!/bin/sh
set -eu
project=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
toolchain=${CROSS_TC:-arm-linux-gnueabihf}
go=${GO:-go}
fbink="$project/build/FBInk-v1.25.0"
mkdir -p "$project/build"
archive="$project/build/fbink.tar.xz"
checksum=d598e99ed20994e08e1bb768512bc55c97cee941ffe6b1ac237aa754690e1ed5
if ! printf '%s  %s\n' "$checksum" "$archive" | sha256sum --status -c 2>/dev/null; then
    curl -fsSL --retry 2 https://github.com/NiLuJe/FBInk/releases/download/v1.25.0/FBInk-v1.25.0.tar.xz -o "$archive.tmp"
    printf '%s  %s\n' "$checksum" "$archive.tmp" | sha256sum -c
    mv -f "$archive.tmp" "$archive"
fi
if [ ! -f "$fbink/fbink.h" ]; then tar -xf "$archive" -C "$project/build"; fi
GIT_CEILING_DIRECTORIES="$project/build" make -C "$fbink" -j "${BUILD_JOBS:-4}" KINDLE=1 MINIMAL=1 \
    DRAW=1 IMAGE=1 BITMAP=1 CROSS_TC="$toolchain" staticlib
stage=$(mktemp -d "$project/build/.package-installer.XXXXXX")
trap 'rm -rf "$stage"' EXIT HUP INT TERM
out="$stage/kindlepackages"
mkdir -p "$out/runtime" "$out/licenses"
(
    cd "$project/installer"
    CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 "$go" build -mod=readonly -trimpath -ldflags '-s -w'         -o "$out/installer" .
    go_root=$("$go" env GOROOT)
    GOOS=linux GOARCH=arm CGO_ENABLED=0 "$go" list -mod=readonly -deps \
        -f '{{with .Module}}{{if not .Main}}{{.Dir}}{{end}}{{end}}' . | sort -u > "$stage/modules"
    while IFS= read -r module; do
        [ -n "$module" ] || continue
        cp "$module/LICENSE" "$out/licenses/$(basename "$module")-LICENSE"
    done < "$stage/modules"
)
"$toolchain-gcc" -std=c11 -O2 -Wall -Wextra -Werror -I"$fbink" -I"$project/src" \
    "$project/src/package-panel.c" "$project/src/touch.c" "$fbink/Release/libfbink.a" \
    -lm -o "$out/panel"
"$toolchain-strip" --strip-unneeded "$out/panel"
cp "$fbink/LICENSE" "$out/licenses/FBInk-LICENSE"
cp "$project/extensions/kindlepackages/"*.xml "$project/extensions/kindlepackages/"*.json \
    "$project/extensions/kindlepackages/"*.sh "$out/"
sysroot=$("$toolchain-gcc" -print-sysroot)
for library in ld-linux-armhf.so.3 libc.so.6 libm.so.6; do
    cp -L "$sysroot/lib/$library" "$out/runtime/"
done
cp -L "$("$toolchain-gcc" -print-file-name=libgcc_s.so.1)" "$out/runtime/libgcc_s.so.1"
if [ -n "${PUBLISHER_KEYS_DIR:-}" ]; then
    # Public keys only, indexed by a compiled catalog package ID.
    keys=$(realpath -- "$PUBLISHER_KEYS_DIR")
    (cd "$project/installer"; "$go" run . catalog) > "$stage/catalog"
    mkdir -p "$out/publishers"
    tab=$(printf '\t')
    while IFS="$tab" read -r id label; do
        [ -f "$keys/$id.pub" ] || continue
        (cd "$project/installer"; "$go" run keycheck.go "$keys/$id.pub")
        cp "$keys/$id.pub" "$out/publishers/$id.pub"
    done < "$stage/catalog"
fi
if [ -n "${CA_BUNDLE:-}" ]; then cp "$CA_BUNDLE" "$out/ca-certificates.crt"; fi
archive="$project/build/kindle-package-installer-0.1.0.tar.gz"
tar -C "$stage" -czf "$stage/out.tar.gz" kindlepackages
mv "$stage/out.tar.gz" "$archive"
printf '%s\n' "$archive"
