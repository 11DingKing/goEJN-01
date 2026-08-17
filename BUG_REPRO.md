# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

并网申请之后负荷状态和实际不一致，请帮我修复。

黑启动母线电压恢复后调 POST /api/v1/grid-connections 发起并网申请，接口返回的 shed_loads 里 4 条非一级负荷（居民生活区、商业区、工业园区、农业灌溉）都是 energized=false、shed=true，看起来一切正常。但紧接着 GET /api/v1/loads，总有一条非一级负荷还是 energized=true、shed=false：这次是工业园区，重启服务再跑一遍可能变成农业灌溉，每次固定漏一条、具体哪一条不固定。一级负荷（额济纳旗人民医院、自来水厂）一直正常保留。

现场影响是调度台上看到的负荷状态和申请回执对不上，值班员不知道该信哪一个。

期望：并网申请触发的甩负荷要把全部非一级负荷的切除结果写进存储，让 GET /api/v1/loads 与申请接口返回的 shed_loads 一致；一级负荷保持带电。修复后请保证 go test ./... 全绿，不要修改或跳过测试。

## 含 Bug 版本

- 仓库：11DingKing/goEJN-01
- 仓库地址：https://github.com/11DingKing/goEJN-01.git
- parent SHA：d6a774a07be082b50cba4ab2408456ceed500289

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/goEJN-01.git bug-repro
cd bug-repro
git checkout --detach d6a774a07be082b50cba4ab2408456ceed500289
go test ./... -run "^TestOffGridLoadSheddingIsPersistedForEveryLoad$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestOffGridLoadSheddingIsPersistedForEveryLoad$" -count=1 -v
?   	ejina-microgrid/cmd/server	[no test files]
=== RUN   TestOffGridLoadSheddingIsPersistedForEveryLoad
    load_shedding_test.go:53: stored fleet still reports non-priority-1 loads as energized: [load-industrial] (want none)
--- FAIL: TestOffGridLoadSheddingIsPersistedForEveryLoad (0.00s)
FAIL
FAIL	ejina-microgrid/internal/app	0.045s
testing: warning: no tests to run
PASS
ok  	ejina-microgrid/internal/config	0.053s [no tests to run]
testing: warning: no tests to run
PASS
ok  	ejina-microgrid/internal/domain	0.045s [no tests to run]
testing: warning: no tests to run
PASS
ok  	ejina-microgrid/internal/scheduler	0.048s [no tests to run]
testing: warning: no tests to run
PASS
ok  	ejina-microgrid/internal/store	0.057s [no tests to run]
testing: warning: no tests to run
PASS
ok  	ejina-microgrid/internal/transport/http	0.051s [no tests to run]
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
$ go test ./... -run "^TestOffGridLoadSheddingIsPersistedForEveryLoad$" -count=1 -v
?   	ejina-microgrid/cmd/server	[no test files]
=== RUN   TestOffGridLoadSheddingIsPersistedForEveryLoad
    load_shedding_test.go:53: stored fleet still reports non-priority-1 loads as energized: [load-agricultural] (want none)
--- FAIL: TestOffGridLoadSheddingIsPersistedForEveryLoad (0.00s)
FAIL
FAIL	ejina-microgrid/internal/app	0.002s
testing: warning: no tests to run
PASS
ok  	ejina-microgrid/internal/config	0.002s [no tests to run]
testing: warning: no tests to run
PASS
ok  	ejina-microgrid/internal/domain	0.002s [no tests to run]
testing: warning: no tests to run
PASS
ok  	ejina-microgrid/internal/scheduler	0.002s [no tests to run]
testing: warning: no tests to run
PASS
ok  	ejina-microgrid/internal/store	0.002s [no tests to run]
testing: warning: no tests to run
PASS
ok  	ejina-microgrid/internal/transport/http	0.003s [no tests to run]
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试通过：go test ./... -run '^TestOffGridLoadSheddingIsPersistedForEveryLoad$' -count=1 -v
全量回归 go test -timeout=120s -count=1 ./... 通过，go build ./... 与 go vet ./... 通过
存储中 4 条非一级负荷全部 shed=true / energized=false，2 条一级负荷保持 energized=true / shed=false，申请接口返回的 shed_loads 计数仍为 4；不得修改或跳过既有测试
