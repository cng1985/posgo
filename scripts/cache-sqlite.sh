#!/usr/bin/env bash
# Some restricted Go proxies cannot follow the large zip's storage redirect.
# Package only the official source tag. go mod download still checks go.sum.
set -euo pipefail
cd "$(dirname "$0")/.."
if go mod download modernc.org/sqlite@v1.23.1 2>/dev/null; then exit 0; fi
tmp=$(mktemp -d)
target=$tmp/proxy/modernc.org/sqlite/@v
mkdir -p "$target"
git clone --quiet --depth=1 --branch=v1.23.1 https://gitlab.com/cznic/sqlite.git "$tmp/src"
go mod download golang.org/x/mod@v0.38.0
cat >"$tmp/pack.go" <<'GO'
package main
import("os";"golang.org/x/mod/module";"golang.org/x/mod/zip")
func main(){
  if e:=zip.CreateFromDir(os.Stdout,module.Version{Path:"modernc.org/sqlite",Version:"v1.23.1"},os.Args[1]);e!=nil{panic(e)}
}
GO
(cd "$(go env GOMODCACHE)/golang.org/x/mod@v0.38.0" && go run "$tmp/pack.go" "$tmp/src") >"$target/v1.23.1.zip"
GOPROXY="file://$tmp/proxy,https://proxy.golang.org" go mod download modernc.org/sqlite@v1.23.1
