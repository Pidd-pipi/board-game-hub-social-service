# BUG 复现说明（boardgame-hub__001）

## Bug 是什么
玩家注册错误传播链断裂：新手机号首次注册时，未找到用户的 `ErrNotFound` 被当成内部错误处理，返回 500「服务器内部错误」。

## 如何触发
```bash
go test ./internal/service -run 'TestRegisterNewPhoneShouldSucceed' -count=1
```

## 错误信息
```
--- FAIL: TestRegisterNewPhoneShouldSucceed
    user_register_error_test.go:15: new phone register should succeed, got err: 服务器内部错误
```
