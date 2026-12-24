#!/bin/sh
# Copy the nvi oracle to where govistress expects it. The built vi loads its
# library from /usr/local/lib, and sandbox-exec drops DYLD_LIBRARY_PATH, so the
# copy gets the library's real path.
set -e
b=${NVI_BUILD:-$HOME/src/nvi/build.unix}/.libs
d=/private/tmp/nvi-oracle
mkdir -p "$d"
cp -L "$b/vi" "$b/libvi.0.dylib" "$d"
install_name_tool -change /usr/local/lib/libvi.0.dylib "$d/libvi.0.dylib" "$d/vi" 2>/dev/null
codesign -fs - "$d/vi" "$d/libvi.0.dylib" 2>/dev/null
