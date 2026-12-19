const { chromium } = require("playwright-core");
const assert = require("node:assert/strict");
(async () => {
  const b = await chromium.launch({
    executablePath: process.env.CHROMIUM || "/usr/bin/chromium",
  });
  try {
    const p = await b.newPage({ viewport: { width: 1366, height: 768 } });
    p.setDefaultTimeout(5000);
    const errors = [];
    p.on("pageerror", (e) => errors.push(e));
    const click = (t) => p.getByText(t, { exact: true }).first().click();
    const wait = (t) => p.getByText(t, { exact: true }).first().waitFor();
    await p.goto("http://127.0.0.1:18082/");
    await click("顾客资料");
    await click("新增顾客");
    await p.getByLabel("姓名").fill("测试顾客");
    await p.getByLabel("手机号").fill("13800000999");
    await p.getByLabel("生日（选填）").fill("1996-05-20");
    await click("保存");
    await wait("测试顾客");
    await click("编辑资料");
    await p.getByLabel("姓名").fill("小雨");
    await p.getByLabel("备注（选填）").fill("周末自取");
    await click("保存");
    await wait("小雨");
    await p.reload();
    await click("顾客资料");
    await p.getByLabel("搜索记录").fill("999");
    await click("编辑资料");
    assert.equal(await p.getByLabel("备注（选填）").inputValue(), "周末自取");
    await p.getByLabel("关闭", { exact: true }).click();
    await click("关联收银");
    await p.locator(".member").filter({ hasText: "小雨" }).waitFor();
    await click("进口香蕉");
    await p.keyboard.press("F8");
    await click("确认收款");
    await wait("收款成功");
    await p.getByLabel("关闭", { exact: true }).click();
    await click("顾客资料");
    await wait("¥5.51");
    await click("消费记录");
    await wait("小票列表");
    await p.getByLabel("收款方式", { exact: true }).selectOption("微信");
    await wait("暂无符合条件的订单");
    await p.getByLabel("收款方式", { exact: true }).selectOption("现金");
    await p.getByLabel("搜索记录").fill("小雨");
    await wait("补打");
    await p.evaluate(() => {
      window.print = () =>
        (window.printed = document.querySelector("#receipt").innerText);
    });
    await click("补打");
    assert.match(await p.evaluate(() => window.printed), /进口香蕉/);
    await click("退款");
    await p.locator(".dialog input").fill("退货");
    await click("已退款，确认入账");
    await p.getByText(/已退款 ·/).waitFor();
    await p.getByLabel("关闭", { exact: true }).click();
    await p.setViewportSize({ width: 390, height: 844 });
    await click("顾客资料");
    await p.locator(".people").getByText("¥0.00", { exact: true }).waitFor();
    await click("消费记录");
    await p
      .locator(".records tbody")
      .getByText("已退款", { exact: true })
      .waitFor();
    assert.equal(await p.locator(".records tbody tr").count(), 1);
    assert(await p.evaluate(() => document.documentElement.scrollWidth <= 390));
    assert.deepEqual(errors, []);
    console.log(
      "customer profile, member pricing, receipt filtering, reprint and refund passed",
    );
  } finally {
    await b.close();
  }
})();
