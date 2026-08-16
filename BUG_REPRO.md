# BUG 复现说明（boardgame-hub__005）

## Bug 是什么
用户详情查询对“不存在”处理错误：未找到用户返回 `(nil, nil)`，接口对不存在的用户 ID 返回空数据而不是 404「资源不存在」。

## 如何触发
```bash
go test ./internal/service -run 'TestGetProfileMissingUserReturnsError'
```

## 错误信息
```
--- FAIL: TestGetProfileMissingUserReturnsError
    user_profile_nil_test.go:12: expected error for missing user, got user=<nil>
```
