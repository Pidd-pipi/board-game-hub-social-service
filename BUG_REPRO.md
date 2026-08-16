# BUG 复现说明（boardgame-hub__002）

## Bug 是什么
桌游详情查询对“不存在”处理错误：未找到记录返回 `(nil, nil)`，接口对不存在的桌游 ID 返回空数据而不是 404「资源不存在」。

## 如何触发
```bash
go test ./internal/service -run 'TestGetMissingBoardGameReturnsError' -count=1
```

## 错误信息
```
--- FAIL: TestGetMissingBoardGameReturnsError
    board_game_nil_test.go:13: expected error for missing board game, got game=<nil>
```
