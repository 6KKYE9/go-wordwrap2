# go-wordwrap2

按列宽折行，但比一般的换行工具多管一件事：遇到一个超长的单词（比如那种长长的 URL 或者没空格的德语复合词），不会让整行炸开，而是在词里面硬断，保证每行都不超过宽度。

空白让 `strings.Fields` 处理，多个空格当一个分隔符；空行原样保留。

## 装

```bash
go build -o wordwrap ./cmd/wordwrap
```

## 用

```bash
echo "the quick brown fox" | ./wordwrap -width 10
# the quick
# brown fox
```

`-width` 默认 80。从 stdin 整段读进来再折，所以多段文本都能处理。

## 当库用

```go
import "wordwrap2"

wordwrap2.Wrap("the quick brown fox", 10)
// ["the quick", "brown fox"]
```

返回的是不含换行符的字符串切片，怎么拼由你自己定。

## License

MIT
