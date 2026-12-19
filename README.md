# 拾光收银 · PosGo

单门店、小规模零售收银。业务入口 `/` 对应 web，管理入口 `/admin/` 对应 web-admin，可通过右上角账号菜单切换。两端分别登录，共用数据。前端使用 Vue 3、Vite，管理端使用 Element Plus。Go 服务采用 Gin、Fx、GORM 和 SQLite。

## 本地运行

需要 Go 1.27+、Node.js 22 或 24、npm 和 Bash。在仓库根目录执行

```bash
bash scripts/build.sh
POS_DEMO=1 ./posgo
```

默认监听 127.0.0.1 的 8080 端口。可用 POS_ADDR 指定监听地址。使用 /health/live 及 /health/ready 检查存活和就绪，保留 GET /health。构建脚本根据锁文件安装依赖，构建两端，校验 Go 模块，运行测试并编译服务。两端静态资源编译进二进制。前端修改后执行 npm run build，再执行 go build -tags nomsgpack -o posgo ./cmd/server 并重启。当前云工作区可用 bash scripts/cloud.sh 安装 Go 并完成构建。

**演示模式会自动登录，任何能访问的人都能操作管理端。** 仅用于本机测试，使用独立 data/demo.db。演示收银员小林首次启动已开班，管理账号为 admin。请勿录入真实顾客信息。

## 初始化独立门店

关闭演示进程后，在 Bash 中执行如下命令。第一次启动时设置 admin 密码（8 至 72 字节），创建空白 data/app.db。后续启动不需要提供该变量，修改变量不会重置已有密码。

```bash
unset POS_DEMO
read -rs -p '设置初始管理密码 ' initial_password
POS_ADMIN_PASSWORD="$initial_password" GIN_MODE=release ./posgo
unset initial_password
```

1. 管理端登录 admin，在员工管理新建收银账号。商品管理中添加 SKU。同名商品按规格分组，条码全店唯一。可选择内置图片、增加规格、修改价格、下架、调库存与查询流水。库存预警阈值为 10。
2. 业务端登录收银账号，交班页面开班并登记备用金。按 F2 在搜索框扫描条码，扫码枪需配置回车后缀。也可直接点选商品。会员打 9.5 折后按分四舍五入，再减整单优惠。挂单仅保存在当前浏览器、当前员工下，不锁库存，请避免多标签同时开单。
3. F8 打开结算。现金计算找零。微信和支付宝支持顾客扫码或收银员使用扫码枪扫顾客付款码，系统确认支付成功后自动入账。银行卡仍需先通过外部终端完成支付并核对凭证。订单支持浏览器打印和整单退款。带渠道流水的微信、支付宝订单请直接选择原路退款，切勿另行转账。店员只可查看及退回本人订单。管理员处理跨员工退款前需要在管理端班次页开班。
4. 交班时输入实点现金，核对差额。报表按浏览器本地日统计，退款计入实际退款日，可导出 CSV。切换页面或账号菜单中的刷新数据可获取其他终端的最新变动。
5. 停服后备份数据库和部署版本，恢复前保留原库并验证订单、库存与班次。数据库含个人信息，备份须限制访问。上线前需配置 HTTPS、复核登录限流、安全备份及恢复演练，并按实际门店要求核验支付与票据。

## 测试与结构

- `go test -tags nomsgpack ./...` 覆盖退款、重试、金额校验、事务回滚、并发库存、班次、会员、账号权限及流水。
- 构建后运行 `bash scripts/e2e.sh`，默认使用 /usr/bin/chromium（可通过 CHROMIUM 指定），在临时目录独立启动演示库，验证建档、扫码、挂单、收银、退款、流水及手机布局。
- cmd/server 只调用 app.Run。internal/app 组装 Fx，internal/modules 包含身份、商品、会员、结算、汇总模块，internal/platform 提供配置、安全、数据库、响应和 HTTP 生命周期。migrations 随程序编译。依赖 go-common v0.4.0，默认 SQLite。双端分别有独立的 package.json、锁文件和构建目录。
- 功能基线见 [功能清单](docs/requirements/software-feature-list.md) 和 [SRS](docs/requirements/software-requirements.md)，设计见 ui/posgo-register-admin-design.png 和 ui/flows。协议与权限见 [接口说明](docs/api/contracts.md)，验收范围见 [检查表](docs/acceptance/v3.22.md)。
- 当前适合小规模单店，兼容接口仍按身份读取全量快照。暂不支持混合支付、部分退款、电子发票和硬件直连。

## 配置、发布与升级

1. 启动定位使用 --base-dir、--config-dir、--data-dir、--profile 或 APP_BASE_DIR、APP_CONFIG_DIR、APP_DATA_DIR、APP_PROFILE。默认在工作目录查找 configs/application.yaml。可选 dev 或 pro，仅加载对应的覆盖文件。pro 启用 Secure Cookie，须使用 HTTPS 反代，禁止演示模式。监听可用 APP_SERVER_HOST 和 APP_SERVER_PORT 调整。
2. 数据库配置顺序为基础文件、环境文件、独立数据库文件、环境变量。GITGO_DB_CONFIG 相对 configs 目录，文件仅含 database 段。可用 GITGO_DB_DRIVER 和 GITGO_DB_DSN 指定网络数据库，用 GITGO_DB_PASSWORD 注入分项口令。禁止将含口令的配置文件放入源码或发布包。只在专用空库或已核验的同版本库上启动。迁移以单实例停写方式执行，不能多实例并发升级。
3. 从旧版升级先停服，保存原程序、配置和完整数据库的一致性备份。复制根目录 posgo.db 到空的 data/app.db，演示库对应 data/demo.db。存在日志或 WAL 文件时用 SQLite 在线备份接口生成一致性文件。不要覆盖新库。先在副本核验迁移记录、订单数、班次余额与库存，再切换。失败时先停服，恢复同一时点的程序、配置和数据库，避免旧程序直连新结构。恢复后复核会话和升级期间的外部收款。重置管理员密码需停服后安全注入 POS_ADMIN_PASSWORD，执行 ./posgo --reset-admin，完成后移除变量。
4. 只构建单端可执行 node scripts/build-frontend.mjs web --install 或将 web 换为 web-admin。发布使用 node scripts/release.mjs 1.1.0 linux/amd64 或 Windows 的 scripts/build-platforms.cmd。每次使用新的版本号，产物位于 release。发布前检查配置模板无真实凭据。包内 SHA256SUMS 用于传输完整性检查，须另行验证发布来源。
5. 解压 Linux 包，执行 sh posgo.sh start、status、logs、restart 或 stop。systemd 部署先准备 root 专用 /etc/posgo.env，首次提供 POS_ADMIN_PASSWORD。在已备份的目标机上执行 sh install-linux.sh。程序安装至 /opt/posgo，数据目录 /var/lib/posgo。自定义端口时设置 POS_READY_URL。升级保留配置，旧二进制和 Unit 以 .previous 保存。恢复 Unit 后执行 systemctl daemon-reload，再启动和检查就绪。

## 单店促销

进入管理端的「促销管理」，选择满减、分级折扣或买高赠低模板，也可新建活动。核对有效期、商品范围、会员条件和收款渠道后保存。新活动默认启用，模板本身不影响售价。活动按北京时间执行，数字越小优先级越高。

收银台加购后自动试算，点击「促销明细」可参加手动活动、选赠品或输入现金券码。变更会员、商品和支付方式后请核对应收。赠券码打印在小票上，限后续订单一次使用。会员券须关联原会员。退发券单前要先退用券单，整单退款会同步撤回活动积分和赠券、恢复已用券及库存。

升级前停写并备份数据库。启动时第 3 版迁移增加促销、现金券、会员积分和订单权益快照。详见[接口契约](docs/api/contracts.md)和[促销验收](docs/acceptance/promotions.md)。

## 微信支付和支付宝

管理端进入 **支付配置**，收银端按 F8 选择微信或支付宝，可选「顾客扫码」生成动态二维码，或选「扫码枪收款」扫描顾客付款码。扫码枪使用键盘输入模式并追加回车，回车即提交扣款。原 sale 接口不能再手工确认这两种方式。

正式门店部署前请备份数据库并配置独立的 POS_PAYMENT_KEY、HTTPS 回调与商户密钥。演示模式禁用真实支付。详细步骤见[支付配置与验收](docs/acceptance/payments.md)。在小票详情点击「原路退款」，填写原因并确认。退款未确认时，通过小票列表「退款待确认」继续查询。现金、银行卡和无支付流水的历史订单仍需人工退回后记账。

## 顾客资料和小票

- 收银端「顾客资料」支持建档、资料编辑、积分与消费统计。档案沿用会员体系，关联收银后享九五折。点击「消费记录」可查看该顾客的小票。仅在顾客同意时填写可选生日及备注。
- 「小票列表」支持按销售日期、支付方式、退款状态筛选，可搜索小票号、商品、条码、顾客姓名、手机号、收银员及交易流水。点击「补打」使用浏览器打印。可搜索退款单号核对处理结果。
- 店员只看本人经手的小票及相关消费统计，管理员可查看全店。顾客档案全店共享。升级前备份数据库，第 5 版迁移为会员增加生日、备注和资料版本。
