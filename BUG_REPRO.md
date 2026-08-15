# Bug 复现说明

## Bug 是什么

`WriteAll` 写完一批文件并成功返回后，部分文件句柄仍未释放。调用方立刻 `os.Remove` 时，Windows 报 `The process cannot access the file because it is being used by another process`。文件内容本身可以写出来，只是返回后还不能被删除或挪走。

## 如何触发

```bash
go test ./internal/lease/ -run TestWriteAllRoundTrip -count=1 -v
# 或本轨迹新建回归：
go test ./internal/lease/ -run TestWriteAllFilesRemovableAfterReturn -count=1 -v
```

## 错误信息（修前）

```
--- FAIL: TestWriteAllFilesRemovableAfterReturn
    writeall_release_test.go:52: remove a.txt: ... The process cannot access the file because it is being used by another process.
FAIL
```

修好后上述用例应 PASS，`go test ./... -count=1` 全绿。
