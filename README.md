# go-rinlint

Go のリンター集です。各リンターは `golang.org/x/tools/go/analysis` の `Analyzer` で、動かす道具には依存しません。

## 構成

| パッケージ | 役割 |
| --- | --- |
| `funcname` などリンターごとのパッケージ | `Analyzer` だけを公開します |
| `golangci/funcname` などリンターごとのパッケージ | そのリンターを golangci-lint のモジュールプラグインとして登録します |
| `golangci` | 登録の共通部品です。golangci-lint に依存するのは `golangci` の下だけです |

リンターは 1 個ずつ選んで使います。動かす道具を替えるときも、リンター側は変えません。

## golangci-lint から使う

使うリンターだけを `.custom-gcl.yml` に並べます。

```yaml
plugins:
  - module: github.com/rin2yh/go-rinlint
    import: github.com/rin2yh/go-rinlint/golangci/funcname
  - module: github.com/rin2yh/go-rinlint
    import: github.com/rin2yh/go-rinlint/golangci/nocomment
```

`.golangci.yml` の `settings.custom.<名前>.settings` に書いた値は、そのリンターのフラグに渡ります。
