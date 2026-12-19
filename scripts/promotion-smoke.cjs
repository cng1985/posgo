const { chromium } = require("playwright-core");
const assert = require("node:assert/strict");
(async () => {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM || "/usr/bin/chromium",
  });
  const p = await browser.newPage({ viewport: { width: 1440, height: 900 } });
  const base = "http://127.0.0.1:18082/";
  const errors = [];
  p.on("pageerror", (e) => errors.push(e));
  p.setDefaultTimeout(5500);
  const click = (name) => p.getByText(name, { exact: true }).first().click();
  const wait = (name) => p.getByText(name, { exact: true }).first().waitFor();
  const screen = (name) =>
    process.env.QA_DIR
      ? p.screenshot({ path: process.env.QA_DIR + "/" + name + ".png" })
      : Promise.resolve();
  try {
    await p.goto(base + "admin/");
    await click("促销管理");
    await wait("尚未创建促销活动");
    await screen("promotions");
    await click("满 298 减 50");
    const form = p.locator(".editor");
    await form.getByPlaceholder("例如 周末水果满减").fill("夏日满 10 减 2");
    await form.locator(".tier input[type=number]").nth(0).fill("10");
    await form.locator(".tier input[type=number]").nth(1).fill("2");
    await screen("rule");
    await click("保存活动");
    await wait("夏日满 10 减 2");
    await p.goto(base);
    await click("进口香蕉");
    await p.locator(".step button").last().click();
    await wait("夏日满 10 减 2");
    await wait("¥9.60");
    await screen("sale");
    await p.keyboard.press("F8");
    await click("确认收款");
    await wait("收款成功");
    assert.match(await p.locator("#receipt").innerText(), /夏日满 10 减 2/);
    assert.match(await p.locator("#receipt").innerText(), /9\.60/);
    await p.emulateMedia({ media: "print" });
    assert(await p.locator("#receipt").isVisible());
    await p.emulateMedia({ media: "screen" });
    await click("退款");
    await p.locator(".dialog input").fill("test");
    await click("已退款，确认入账");
    await p.getByText(/已退款 ·/).waitFor();
    await p.goto(base + "admin/");
    await click("促销管理");
    await click("停用");
    await click("确定");
    await wait("已停用");
    await click("新建活动");
    await form.getByPlaceholder("例如 周末水果满减").fill("满五赠饮");
    await form.locator("select").first().selectOption("exchange");
    await form.locator(".tier input[type=number]").first().fill("5");
    await form.locator(".tier .el-select").click();
    await p
      .locator(".el-select-dropdown__item:visible")
      .filter({ hasText: "可口可乐" })
      .first()
      .click();
    await form.locator("h2").click();
    await click("保存活动");
    await wait("满五赠饮");
    await p.goto(base);
    await click("进口香蕉");
    await wait("可选赠品");
    await p.getByRole("button", { name: "促销明细" }).click();
    await p.locator(".dialog .option").filter({ hasText: "免费赠送" }).click();
    await p.locator(".dialog .option.selected").waitFor();
    await click("完成");
    await wait("换购 1 件");
    await p.keyboard.press("F8");
    await click("确认收款");
    await wait("收款成功");
    assert.match(await p.locator("#receipt").innerText(), /可口可乐/);
    assert.match(await p.locator("#receipt").innerText(), /5\.80/);
    assert.deepEqual(errors, []);
    console.log(
      "promotion creation, automatic pricing, receipt, refund, disable and free gift passed",
    );
  } catch (e) {
    console.log((await p.locator("body").innerText()).slice(-650), errors);
    await screen("failure");
    throw e;
  } finally {
    await browser.close();
  }
})();
