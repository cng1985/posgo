# 接口基线与权限

兼容 968d92c。两端以 POST JSON 请求 /api/ 和 /api/admin/，分别使用 HttpOnly 的 posgo 和 posgoAdmin 会话。同源访问，拒绝跨站提交。响应保留 code、msg、可选 data，成功码 200。失败时按 HTTP 和业务码处理。X-Request-ID 由服务端生成。无权限返回 403，未登录 401，请求过大 413，登录超限 429。未注册的管理动作不会在业务端分派。

|动作|权限及范围|写入审计|
|---|---|---|
|session、login、logout、demo|公开，demo 仅本机演示，登录每 IP 每分钟 20 次|登录失败不保存提交内容|
|state|dashboard:read，员工仅本人班次和订单，管理员可读审计|只读|
|member|member:create，店内共享|会员 ID|
|open、close|shift:open、shift:close，仅本人|开班与交班|
|sale、refund|order:sale、order:refund，须在班，非管理员只能退本人订单|订单编号、渠道、净变动|
|products/search|product:read，业务端仅显示在售 SKU，管理端含下架|只读|
|product、stock、history|管理端 product:write、inventory:adjust、inventory:read|商品变更及库存调整，history 只读|
|reports/export|管理端 report:export，1、7、30 天|导出授权记录，未获授权不生成下载|
|user、toggle|管理端 account:create、account:toggle|记录操作对象，不记录登录口令|

单店用户的 Admin 字段关联管理员或店员角色，固定权限表见 platform/domain。每次请求查会话并重新判权，停用时同事务撤销会话。写操作在事务中锁定并复核身份。日志只允许追加，管理员可查最近 500 条。长期保留在数据库，按 RequestID 查询 logs.request_id。失败记录在回滚后独立提交，写入通道失效时发出结构化错误日志，运维应配置告警。

## 兼容方案

原接口保留 PascalCase、数字 ID、人民币分和整数数量，避免旧客户端误算。sale 的 Ticket 相同且参数一致时读取已有收据。查询 /api/admin/products/search 传入 {"page":1,"size":20,"keyword":"牛奶","low":false}，返回顶层 code、msg、data、total、page、page_size。商品 id、stock 为十进制字符串，price 为两位小数元，管理端额外提供 hidden。更新、库存和流水兼容两种 ID 输入。未迁移的接口在单独版本评审前不切换字段单位。时间为带时区 RFC3339，报表按浏览器当地日期分组。

## 单店促销

|POST 路径|权限|请求和响应|
|---|---|---|
|/api/admin/promotions/search|promotion:manage|Page、Size（1–100）、Keyword，按 ID 倒序分页|
|/api/admin/promotions/save|promotion:manage|ID 为十进制字符串，新建用 "0"、Version 为 0。提交完整 Rule，返回数字 ID。修改需原版本，版本冲突返回 409，类型不可改。启停修改 Enabled，写入审计|
|/api/promotions/quote、/api/admin/promotions/quote|promotion:quote|输入购物车，返回 Subtotal、Total、Options、Offers、Gifts、Result 和 Stamp。试算不预留库存或锁定权益|

促销与原收银链路共用整数分、数字 SKU 和会员编号。Rule 的 Start、End 使用 YYYY-MM-DD，From、Until 使用 HH:mm，Days 从星期日 0 起，均按北京时间且包含端点。Audience 可取 all、member、guest。SKUs 与 Categories 二选一，两者均空表示全店。Tiers 按 Min 升序，金额类 Min 用分，件数类用件，折扣 Value 用基点（8000 为八折）。Gifts 是候选 SKU，GiftQty 是数量，GiftPrice 是每件换购价。

|Kind|含义|
|---|---|
|rate、bundle、unit、minus|满件折扣、组合总价、单件价、满件减额，可另设 Extra 减额|
|rank、gift|逐件折扣、买高赠低|
|reduce、discount、voucher|满额立减、满额折扣、赠现金券|
|exchange、credit|定价换购（含免费）、满购额度抵换购款|

试算请求示例

```json
{"Items":[{"ID":1,"Price":890,"Qty":2}],"MemberID":0,"Discount":0,"Method":"现金","Choice":{"Manual":[],"Gifts":{},"Coupon":""}}
```

Choice.Manual 是手动活动编号数组，Gifts 是活动编号到所选 SKU 编号的映射，每项活动最多选一种。Coupon 是现金券码。sale 原样提交上述字段及 Stamp、Total、Paid、Ticket、Note。不要把换购行追加到 Items。服务器在事务中重新定价和检查权益，有活动命中或抵券时必须带有效 Stamp。报价变化返回 409，重新试算并核对金额。相同 Ticket 的一致重试返回原订单。订单 Benefit 保存命中活动编号、版本、名称、节省额、会员折扣、积分、抵券额、发券信息和禁退标记。

## 扫码收款

- 管理端 POST `/api/admin/payments/settings` 读取 Ready、Channels。POST `/api/admin/payments/save` 以 payment:manage 权限提交 Method、Version、Enabled、NotifyBase、AppID、PrivateKey、PublicKey。微信额外要求 Merchant、Serial、PublicID 和 APIKey。首版传 Version 0，修改传当前版本。响应不回显 PrivateKey、APIKey。state 的 PaymentMethods 只列出已启用的渠道名。
- POST `/api/payments/start` 要求 order:sale 及有效班次。沿用 sale 输入，Method 为微信或支付宝，必须有报价 Stamp，Paid 与 Total 均填应收分。服务端重新计价，Ticket 对应唯一支付尝试。响应含 Number、Ticket、Method、Status、Total、Image、Message、OrderID。Image 是待付款二维码 PNG 数据 URI。
- POST `/api/payments/status` 按 Ticket 查本人记录，空请求查本人待支付，Cancel 为 true 时先核实再关单。Status 为空表示未找到，pending 继续查单，paid 读取 OrderID，closed 保留购物车并换新 Ticket。失败或超时不可据此判定顾客未付款。
- 通知入口和运维边界见[支付配置与验收](../acceptance/payments.md)。回调只作为验签后的查单触发器。支付单行锁保证通知和轮询并发时只生成一次销售订单。小票展示 PaymentNo 和 TradeID。

## 顾客资料和小票

收银端与管理端的 member 接口兼容原 Name、Phone，新增可选 Birthday（YYYY-MM-DD）、Remark（最多 200 字）。POST member/update 使用 member:update 权限，提交完整资料及 state 返回的 ID、Version。资料版本冲突或手机号重复返回 409。修改不覆盖积分，审计只记录顾客编号。

小票列表基于 state 已授权的 Orders、本地日期和当前顾客档案过滤，每页 20 张。小票补打只读，不触发销售或退款。关联顾客后价格仍由后端试算。

## 付款码和原路退款

- 设置渠道参数可额外传 StoreID（微信付款码门店编号）。payments/start 默认生成付款二维码。收银员扫顾客时传 Barcode=true、AuthCode（数字字符串），微信为 10–15 开头的 18 位，支付宝为 25–29 开头的 16–24 位。仅首次提交付款码，后续调用 payments/status 仅需 Ticket。通过 Cancel=true 请求撤销。付款码模式不返回二维码。
- 两端 POST payments/refund 使用 order:refund。首次传 ID、Note（原因最多 80 字节）。金额和原渠道流水由服务端读取。返回 Number（商户退款号）、Done（已核实并完成账务处理）。查询传 ID 与 Query=true，确认要重试原申请时传 ID 与 Retry=true。重复提交复用同一退款号。已关联支付流水的订单不能通过原 refund 手工冲账。
- 微信使用 API v3 codepay、reverse 和 domestic/refunds，支付宝使用 alipay.trade.pay、cancel、refund、fastpay.refund.query。支付宝 10003 只表示处理中。退款号非空且 Refund 为空时为待确认，列表筛选与重查使用原订单 ID。
