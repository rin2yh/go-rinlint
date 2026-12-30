# go-rinlint

Go のリンター集です。各リンターは `golang.org/x/tools/go/analysis` の `Analyzer` で、動かす道具には依存しません。

## 構成

| パッケージ | 役割 |
| --- | --- |
| `funcname` などリンターごとのパッケージ | `Analyzer` だけを公開します |
| `rinlint`（ルート） | `Linters()` で全リンターの一覧を返します |
| `golangci` | 一覧を golangci-lint のモジュールプラグインとして登録します |
| `cmd/rinlint` | 一覧を単体のコマンドとして動かします |

動かす道具を替えるときは、`Linters()` を受け取るパッケージを 1 つ足します。リンター側は変えません。

## golangci-lint から使う

`.custom-gcl.yml`:

```yaml
plugins:
  - module: github.com/rin2yh/go-rinlint
    import: github.com/rin2yh/go-rinlint/golangci
```

`.golangci.yml` の `settings.custom.<名前>.settings` に書いた値は、そのリンターのフラグに渡ります。

## 単体で使う

```sh
go run github.com/rin2yh/go-rinlint/cmd/rinlint -funcname.verbs=archive ./...
```
