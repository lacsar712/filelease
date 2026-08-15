# filelease

批量将内容写入目录下的多个文件。

## 构建 / 测试

```bash
go build ./...
go test ./... -count=1
go run ./cmd/writedemo
```

## 本题

含 Bug 的修前树：`WriteAll` 成功返回后，写入的文件仍被占用，立刻 `os.Remove` 会失败。详见 `BUG_REPRO.md`。
