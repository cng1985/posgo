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
