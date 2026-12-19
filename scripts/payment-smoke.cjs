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
      paid = false,
      refund = 0,
      code = "";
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
          PaymentNo: "PG-TEST",
          RefundNo: refund ? "RF-TEST" : "",
          Refund: refund === 2 ? new Date().toISOString() : null,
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
      const { Method, Total, Ticket, Barcode, AuthCode } = r
        .request()
        .postDataJSON();
      if (Barcode) code = AuthCode;
      attempt = {
        Barcode,
        Message: Barcode ? "等待支付确认" : "",
        Method,
        Total,
        Ticket,
        Number: "TEST-PAY-123",
        Status: "pending",
        Image: Barcode
          ? ""
          : "data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///ywAAAAAAQABAAACAUwAOw==",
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
    await p.route("**/api/payments/refund", (r) => {
      const x = r.request().postDataJSON();
      if (x.ID !== 999 || (!refund && x.Note !== "测试原路退款"))
        throw Error("refund request");
      refund = x.Query ? 2 : 1;
      return ok(r, { Number: "RF-TEST", Done: refund === 2 });
    });
    await p.goto(base);
    for (const [method, digits] of [
      ["微信", "131234567890123456"],
      ["支付宝", "281234567890123456"],
    ]) {
      if (!attempt) await click("进口香蕉");
      await p.keyboard.press("F8");
      await click(method);
      await click("扫码枪收款");
      const input = p.getByLabel("顾客付款码", { exact: true });
      await input.waitFor();
      await p.getByText("确认" + method + "扣款", { exact: true }).waitFor();
      await p.waitForFunction(
        () => !document.querySelector(".payment .primary").disabled,
      );
      assert(await input.evaluate((el) => el === document.activeElement));
      await p.keyboard.type(digits);
      await p.keyboard.press("Enter");
      await p.getByText("等待支付确认").waitFor();
      assert.equal(code, digits);
      assert(
        !(await p.evaluate(() => JSON.stringify(localStorage))).includes(
          digits,
        ),
      );
      await p.reload();
      await click("撤销收款");
      await p.locator(".gateway").waitFor({ state: "hidden" });
      assert.equal(attempt.Status, "closed");
    }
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
    await click("原路退款");
    await p.getByLabel("退款原因").fill("测试原路退款");
    await click("确认原路退款");
    await click("查询退款结果");
    await p.getByText(/已退款 ·/).waitFor();
    assert.equal(refund, 2);
    assert.match(await p.locator("#receipt").innerText(), /RF-TEST/);
    assert.deepEqual(errors, []);
    console.log(
      "mock payment settings, barcode, QR, reload, reversal, refund and receipt passed",
    );
  } finally {
    await browser.close();
  }
})();
