# BUG 复现说明（boardgame-hub__004）

## Bug 是什么
统一分页参数归一化失效：`Page <= 0` 未纠正为 1，`PageSize` 非法或超过 100 时未纠正为默认 10，导致分页 offset/limit 错乱。

## 如何触发
```bash
go test ./internal/dto -run 'TestPageQueryNormalizeDefaults|TestPageQueryNormalizeClampsLargeSize'
```

## 错误信息
```
--- FAIL: TestPageQueryNormalizeDefaults
    pagination_test.go:9: Page = 0, want 1
```
