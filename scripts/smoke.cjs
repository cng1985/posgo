const { chromium } = require("playwright-core"),
  assert = require("node:assert/strict");
(async () => {
  let b = await chromium.launch({
    executablePath: process.env.CHROMIUM || "/usr/bin/chromium",
  });
  let p = await b.newPage({ viewport: { width: 1366, height: 768 } });
  p.setDefaultTimeout(6000);
  let errors = [];
  p.on("pageerror", (e) => errors.push(e));
  let click = (t) => p.getByText(t, { exact: true }).first().click(),
    wait = (t) => p.getByText(t, { exact: true }).first().waitFor();
  const base = "http://127.0.0.1:18082/";
  try {
    await p.goto(base + "admin/");
    const download = p.waitForEvent("download");
    await click("导出");
    assert.equal((await download).suggestedFilename(), "销售报表.csv");
    await click("操作日志");
    await wait("销售报表导出授权");
    await click("商品管理");
    await click("新增 SKU");
    let code = Date.now().toString();
    for (const [i, v] of [
      "测试商品" + code,
      "大杯",
      "饮料",
      code,
      "12.30",
      "19",
    ].entries())
      await p.locator(".dialog input:not([type=checkbox])").nth(i).fill(v);
    await click("保存");
    await wait(code);
    const filter = p.getByPlaceholder("商品、分类或条码");
    await filter.fill("zero-match-" + code);
    await wait("暂无匹配的 SKU");
    await filter.fill(code);
    await wait(code);
    await p
      .locator("tr")
      .filter({ hasText: code })
      .getByText("编辑", { exact: true })
      .click();
    await click("保存");
    await p.locator(".dialog").waitFor({ state: "hidden" });
    console.log("created, searched and updated SKU");
    await p.goto(base);
    await click("红富士苹果");
    await p.locator(".option").first().click();
    let scan = p.locator(".search input");
    await scan.fill(code);
    await scan.press("Enter");
    await click("挂单");
    await click("取单 (1)");
    await p.locator(".option").click();
    await click("优惠");
    await p.locator(".dialog input").fill("2");
    await click("确认优惠");
    await p.keyboard.press("F8");
    await p.locator(".dialog input").first().fill("20");
    await click("确认收款");
    await wait("收款成功");
    assert.match(await p.locator("#receipt").innerText(), /19.20/);
    await click("退款");
    await p.locator(".dialog input").fill("test");
    await click("已退款，确认入账");
    await p.getByText(/已退款 ·/).waitFor();
    console.log("paid and refunded");
    await p.goto(base + "admin/");
    await click("商品管理");
    await wait(code);
    assert.match(
      await p.locator("tr").filter({ hasText: code }).innerText(),
      /19\s+在售/,
    );
    await p.locator("tr").filter({ hasText: code }).getByText("流水").click();
    await wait("期初入库");
    await wait("销售 #1");
    await wait("退款 #1");
    await p.setViewportSize({ width: 390, height: 844 });
    await p.goto(base);
    await click("进口香蕉");
    await p.locator("button.mobile.primary").click();
    await p.locator(".cart.visible").waitFor();
    assert(await p.evaluate(() => document.documentElement.scrollWidth <= 390));

    assert.deepEqual(errors, []);
    console.log("restocked, mobile ok");
  } catch (e) {
    console.log((await p.locator("body").innerText()).slice(-500));
    throw e;
  } finally {
    await b.close();
  }
})();
