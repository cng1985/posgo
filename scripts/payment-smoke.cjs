// Simulate only the payment boundary. No provider traffic or real credentials.
const { chromium } = require("playwright-core");
const assert = require("node:assert/strict");
(async () => {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM || "/usr/bin/chromium",
  });
  try {
    const p = await browser.newPage({ viewport: { width: 1366, height: 768 } });
    p.setDefaultTimeout(5500);
    const errors = [];
    p.on("pageerror", (e) => errors.push(e));
    const base = "http://127.0.0.1:18082/";
    const click = (t) => p.getByText(t, { exact: true }).first().click();
    const ok = (route, data) =>
      route.fulfill({ json: { code: 200, msg: "success", data } });
    let saved,
      attempt,
      paid = false;
    await p.route("**/api/**/payments/settings", (r) =>
      ok(r, { Ready: true, Channels: saved ? [saved] : [] }),
    );
    await p.route("**/api/admin/payments/save", (r) => {
      const x = r.request().postDataJSON();
      saved = { ...x, PrivateKey: "", HasPrivate: true, Version: 1 };
      return ok(r, 1);
    });
    await p.route("**/api/**", async (r) => {
      if (!r.request().url().endsWith("/state")) return r.fallback();
      const response = await r.fetch();
      const json = await response.json();
      json.data.Demo = false;
      json.data.PaymentMethods = ["微信", "支付宝"];
      if (paid)
        json.data.Orders.unshift({
          ...json.data.Orders[0],
          ID: 999,
          TradeID: "TEST-ALIPAY-999",
          Method: "支付宝",
          Refund: null,
        });
      return r.fulfill({ response, json });
    });
    await p.goto(base + "admin/");
    await click("支付配置");
    await p.locator(".channels button").last().click();
    const form = p.locator("fieldset");
    await form.getByRole("checkbox").check();
    await form
      .locator("input:not([type=checkbox])")
      .first()
      .fill("202600123456");
    await form.locator("input[type=url]").fill("https://shop.example.com");
    await form.locator("textarea").first().fill("TEST PUBLIC");
    await form.locator("textarea").last().fill("TEST PRIVATE");
    await click("保存支付配置");
    await p.getByText("配置已保存，请用小额订单验证收款").waitFor();
    assert.equal(saved.Method, "支付宝");
    assert.equal(await form.locator("textarea").last().inputValue(), "");
    await p.route("**/api/payments/start", (r) => {
      const { Method, Total, Ticket } = r.request().postDataJSON();
      attempt = {
        Method,
        Total,
        Ticket,
        Number: "TEST-PAY-123",
        Status: "pending",
        Image:
          "data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///ywAAAAAAQABAAACAUwAOw==",
      };
      return ok(r, attempt);
    });
    await p.route("**/api/payments/status", (r) => {
      if (!attempt) return ok(r, {});
      if (r.request().postDataJSON().Cancel) attempt.Status = "closed";
      if (paid) {
        attempt.Status = "paid";
        attempt.OrderID = 999;
      }
      return ok(r, attempt);
    });
    await p.goto(base);
    await click("进口香蕉");
    for (const method of ["微信", "支付宝"]) {
      await p.keyboard.press("F8");
      await click(method);
      await click("生成" + method + "收款码");
      await p.getByAltText("本单支付二维码").waitFor();
      assert.equal(attempt.Method, method);
      await p.reload();
      await p.getByAltText("本单支付二维码").waitFor();
      if (method === "微信") {
        await click("取消收款");
        await p.locator(".gateway").waitFor({ state: "hidden" });
        assert.equal(attempt.Status, "closed");
      } else {
        paid = true;
        await click("查询结果");
        await p.getByText("收款成功", { exact: true }).waitFor();
        assert.match(
          await p.locator("#receipt").innerText(),
          /TEST-ALIPAY-999/,
        );
      }
    }
    assert.deepEqual(errors, []);
    console.log("mock payment settings, QR, reload, cancel and receipt passed");
  } finally {
    await browser.close();
  }
})();
