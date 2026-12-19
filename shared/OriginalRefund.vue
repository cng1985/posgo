<script setup>
import { ref, onMounted, onUnmounted } from "vue";
import { api, refresh, money } from "./store";
const props = defineProps(["order"]);
const emit = defineEmits(["done"]);
const number = ref(props.order.RefundNo),
  note = ref(""),
  busy = ref(false),
  error = ref(""),
  submitted = ref(!!number.value);
let timer,
  disposed = false;
async function processRefund(query = false, retry = false) {
  if (busy.value || disposed) return;
  clearTimeout(timer);
  busy.value = true;
  error.value = "";
  try {
    const result = await api("payments/refund", {
      ID: props.order.ID,
      Note: note.value,
      Query: query,
      Retry: retry,
    });
    number.value = result.Number;
    submitted.value = true;
    if (!query || result.Done) await refresh();
    if (disposed) return;
    if (result.Done) {
      emit("done", props.order.ID);
      return;
    }
    timer = setTimeout(() => processRefund(true), 5000);
  } catch (e) {
    error.value = e.message;
  } finally {
    busy.value = false;
  }
}
onMounted(() => {
  if (submitted.value) processRefund(true);
});
onUnmounted(() => {
  disposed = true;
  clearTimeout(timer);
});
</script>
<template>
  <form @submit.prevent="processRefund()">
    <div class="row due">
      退回顾客的{{ order.Method }}账户<b>{{ money(order.Total) }}</b>
    </div>
    <small>原商户单号 {{ order.PaymentNo }}</small>
    <template v-if="!submitted">
      <p>确认后将向支付平台提交整单退款，请勿另行转账。</p>
      <label
        >退款原因<input
          v-model.trim="note"
          required
          maxlength="26"
          :disabled="busy"
      /></label>
      <button class="primary" :disabled="busy || !note">
        {{ busy ? "正在申请退款…" : "确认原路退款" }}
      </button>
    </template>
    <template v-else>
      <p role="status">
        退款待确认。确认成功后自动恢复库存和权益。可在小票列表重新查询。
      </p>
      <small>退款单号 {{ number }}</small>
      <button
        type="button"
        class="primary"
        :disabled="busy"
        @click="processRefund(true)"
      >
        查询退款结果
      </button>
      <button
        type="button"
        :disabled="busy"
        @click="processRefund(false, true)"
      >
        使用原退款号重试
      </button>
    </template>
    <p v-if="error" class="warn" role="alert">{{ error }}</p>
  </form>
</template>
