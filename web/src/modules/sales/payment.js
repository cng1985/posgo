import { ref, onMounted, onUnmounted } from "vue";
import { api, refresh, notify, show, state } from "../../../../shared/store";

// Never infer payment success from the QR, elapsed time, or a browser event.
export function usePayment(cart, reset) {
  const attempt = ref(null),
    checking = ref(false);
  let timer,
    disposed = false;
  function poll() {
    clearTimeout(timer);
    if (!disposed) timer = setTimeout(() => run(), 3000);
  }
  async function run(sale = null, cancel = false, restore = false) {
    if (checking.value || disposed) return;
    clearTimeout(timer);
    checking.value = true;
    const ticket = attempt.value?.Ticket || cart.value.ticket;
    if (sale)
      attempt.value = {
        Ticket: ticket,
        Method: sale.Method,
        Total: sale.Total,
        Barcode: sale.Barcode,
        Message: sale.Barcode
          ? "正在提交付款码，请勿重复扫码"
          : "正在生成收款码",
      };
    try {
      const request = api(
        sale ? "payments/start" : "payments/status",
        sale || { Ticket: ticket, Cancel: cancel },
      );
      if (sale) delete sale.AuthCode;
      let value = await request;
      if (restore && !value.Status) value = await api("payments/status");
      if (disposed) return;
      if (!value.Status) {
        attempt.value = null;
        return;
      }
      attempt.value = value;
      if (value.Status === "pending") {
        poll();
        return;
      }
      await refresh();
      if (disposed) return;
      if (value.Status === "paid") {
        const order = state.value.Orders.find((o) => o.ID === value.OrderID);
        if (!order) throw Error("已收款，正在读取小票");
        if (value.Ticket === cart.value.ticket) reset();
        show("收款成功", order);
      } else if (value.Status === "closed") {
        if (value.Ticket === cart.value.ticket)
          cart.value.ticket = crypto
            .getRandomValues(new Uint32Array(4))
            .join("-");
        notify(value.Message || "订单已关闭，已释放预留库存");
      }
      attempt.value = null;
    } catch (e) {
      if (!attempt.value) {
        if (!restore) notify(e.message);
        return;
      }
      attempt.value.Message = e.message;
      notify(e.message);
      poll();
    } finally {
      checking.value = false;
    }
  }
  onMounted(() => run(null, false, true));
  onUnmounted(() => {
    disposed = true;
    clearTimeout(timer);
  });
  return { attempt, checking, run };
}
