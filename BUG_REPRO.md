# BUG 复现说明（boardgame-hub__003）

## Bug 是什么
桌游分类校验与文案边界失效：非法分类被判定为合法，非法分类的显示文案也错误返回「策略」，导致非法分类可绕过校验创建。

## 如何触发
```bash
go test ./internal/service -run 'TestBoardGameCategoryBoundary'
```

## 错误信息
```
--- FAIL: TestBoardGameCategoryBoundary
    board_game_category_test.go:15: IsBoardGameCategory('sports') should be false
```
