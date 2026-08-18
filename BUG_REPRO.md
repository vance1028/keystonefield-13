# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

请修复以下问题：对同一批样品做一次过滤排序后，调用方保存的原始切片顺序和内容也被改写，后续查询结果取决于之前调用。

期望行为：搜索与排序只能修改返回副本，输入切片及其底层数组必须保持不变。

修复后请确保相关既有功能不受影响。

## 含 Bug 版本

- 仓库：vance1028/keystonefield-13
- 仓库地址：https://github.com/vance1028/keystonefield-13.git
- parent SHA：c0bd95e68eadaca9ce00fe3b309dacf7a9152b4e

## 复现步骤

```bash
git clone -- https://github.com/vance1028/keystonefield-13.git bug-repro
cd bug-repro
git checkout --detach c0bd95e68eadaca9ce00fe3b309dacf7a9152b4e
go test ./internal/domain -run "^TestSearchSamplesPreservesInputSlice$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/domain -run "^TestSearchSamplesPreservesInputSlice$" -count=1 -v
=== RUN   TestSearchSamplesPreservesInputSlice
    search_copy_test.go:13: input changed from [{ID:2 PlanID:p SiteID: ExternalCode:B Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0} {ID:1 PlanID:p SiteID: ExternalCode:A Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0} {ID:3 PlanID:other SiteID: ExternalCode:C Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0}] to [{ID:1 PlanID:p SiteID: ExternalCode:A Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0} {ID:2 PlanID:p SiteID: ExternalCode:B Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0} {ID:3 PlanID:other SiteID: ExternalCode:C Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0}]
--- FAIL: TestSearchSamplesPreservesInputSlice (0.00s)
FAIL
FAIL	environment-sample-platform/internal/domain	0.002s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/domain -run "^TestSearchSamplesPreservesInputSlice$" -count=1 -v
=== RUN   TestSearchSamplesPreservesInputSlice
    search_copy_test.go:13: input changed from [{ID:2 PlanID:p SiteID: ExternalCode:B Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0} {ID:1 PlanID:p SiteID: ExternalCode:A Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0} {ID:3 PlanID:other SiteID: ExternalCode:C Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0}] to [{ID:1 PlanID:p SiteID: ExternalCode:A Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0} {ID:2 PlanID:p SiteID: ExternalCode:B Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0} {ID:3 PlanID:other SiteID: ExternalCode:C Status: CollectedAt:<nil> ReceivedAt:<nil> ExpiresAt:0001-01-01 00:00:00 +0000 UTC Version:0}]
--- FAIL: TestSearchSamplesPreservesInputSlice (0.01s)
FAIL
FAIL	environment-sample-platform/internal/domain	0.100s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

修复后，搜索与排序只能修改返回副本，输入切片及其底层数组必须保持不变。
定向验证 go test ./internal/domain -run '^TestSearchSamplesPreservesInputSlice$' -count=1 -v 必须通过，相关包测试和 go test ./... -count=1 必须通过，go vet ./... 与 go build ./... 必须通过。
不得删除或跳过公开测试、降低断言强度或绕过目标业务逻辑。
