# PosGo 功能基线

版本 1.1 · 2026-12-19 · 状态 implemented（既有功能）/ reviewed（内部重构技术复核）。维护与技术复核 Codex，业务批准记录未提供。关联 968d92c。原始清单见 ../requirements.md。生命周期 draft → reviewed → approved → implemented → deprecated。

|编号|模块及使用端|角色|功能 / 依赖|优先级|状态和验收点|
|---|---|---|---|---|---|
|F1|identity 双端|员工、管理员|登录、退出、禁用，依赖会话|P0|implemented，禁用撤销会话|
|F2|product web-admin|管理员|SKU 维护、上下架、库存调整、流水|P0|implemented，同名规格与条码唯一|
|F3|checkout web|店员|扫码、购物车、挂单、折扣、实收，依赖 SKU、班次|P0|implemented，扣库与收款单一提交|
|F4|checkout 双端|本人或管理员|订单查询、小票、整单退款、交班|P0|implemented，不重复回补|
|F5|member 双端|两种角色|会员登记与关联|P1|implemented，手机号唯一|
|F6|dashboard web-admin|管理员|汇总、CSV、操作日志|P1|implemented，按退款日记账|
|F7|平台|运维|配置、迁移、构建、备份与恢复|P0|reviewed，见验收记录|

## 1.2 单店促销 · 2026-12-19

维护与技术复核 Codex，参考商品部促销手册。关联 promotion、checkout、dashboard、member。范围及验证见 software-requirements.md。

|编号|模块及使用端|角色|功能 / 依赖|优先级|验收点|
|---|---|---|---|---|---|
|P1|promotion 管理端|管理员|活动编辑、启停、时间、SKU 和类别范围、会员、支付渠道、优先级|P0|未授权拒绝，变更留痕|
|P2|promotion 业务端|店员|自动试算、手选、捆绑与整单、双向叠加|P0|手册算例与结账一致|
|P3|checkout 双端|当班员工|赠品换购、现金券、积分、收据、冲销|P0|库存、权益和金额原子更新|

## 1.3 扫码支付

管理端分别配置微信 Native 和支付宝当面付。收银端支持动态二维码、自动查单、关单、断线恢复和小票流水查询。渠道通知经服务端核验后入账。

## 1.4 顾客资料与小票列表

顾客建档、资料修改、积分及消费汇总、关联收银、历史小票查询与补打。

## 1.5 扫码枪与原路退款

微信付款码、支付宝条码支付、查单与撤销、整单原路退回、退款状态复核和幂等入账。
