<script setup>
import { ref, computed, watch, nextTick } from "vue";
import {
  Plus,
  Printer,
  ShoppingCart,
  UserRound,
  RefreshCw,
} from "lucide-vue-next";
import {
  state as s,
  page,
  show,
  admin,
  date,
  money,
  refresh,
  notify,
} from "./store";
const emit = defineEmits(["attach"]);
const customers = computed(() => page.value === "会员");
const query = ref(""),
  status = ref(""),
  method = ref(""),
  from = ref(""),
  until = ref(""),
  person = ref(0),
  index = ref(1);
const size = 20;
const profiles = computed(() => new Map(s.value.Members.map((a) => [a.ID, a])));
const selected = computed(() => profiles.value.get(person.value));
const totals = computed(() => {
  const result = new Map();
  for (const o of s.value.Orders) {
    if (!o.MemberID || o.Refund) continue;
    const v = result.get(o.MemberID) || { sum: 0, count: 0, last: o.At };
    v.sum += o.Total;
    v.count++;
    result.set(o.MemberID, v);
  }
  return result;
});
function day(at) {
  const d = new Date(at);
  return new Date(d.getTime() - d.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 10);
}
const matches = (...fields) =>
  fields.join(" ").toLowerCase().includes(query.value.trim().toLowerCase());
const results = computed(() => {
  if (customers.value)
    return s.value.Members.filter((a) => matches("#" + a.ID, a.Name, a.Phone));
  return s.value.Orders.filter((o) => {
    const a = profiles.value.get(o.MemberID);
    return (
      (!person.value || person.value === o.MemberID) &&
      (!status.value ||
        status.value ===
          (o.Refund ? "已退款" : o.RefundNo ? "退款待确认" : "已完成")) &&
      (!method.value || method.value === o.Method) &&
      (!from.value || day(o.At) >= from.value) &&
      (!until.value || day(o.At) <= until.value) &&
      matches(
        "#" + o.ID,
        o.Ticket,
        o.TradeID,
        o.PaymentNo,
        o.RefundNo,
        o.Staff,
        o.Method,
        o.Note,
        a?.Name || "散客",
        a?.Phone,
        ...o.Lines.flatMap((l) => [l.Name, l.Code, l.Spec]),
      )
    );
  });
});
const pages = computed(() =>
  Math.max(1, Math.ceil(results.value.length / size)),
);
const rows = computed(() =>
  results.value.slice((index.value - 1) * size, index.value * size),
);
const list = ref();
watch([query, status, method, from, until, person], () => (index.value = 1));
watch(pages, (n) => (index.value = Math.min(index.value, n)));
watch([index, query, person, customers], () => list.value?.scrollTo(0, 0));
function clear() {
  query.value = status.value = method.value = from.value = until.value = "";
  person.value = 0;
  index.value = 1;
}
watch(page, clear, { flush: "sync" });
function receipts(a) {
  page.value = "订单";
  clear();
  person.value = a.ID;
}
async function detail(o, print = false) {
  show("订单详情", o);
  if (print) {
    await nextTick();
    window.print();
  }
}
</script>
<template>
  <main class="listing panel records">
    <div class="row">
      <h2>{{ customers ? "顾客资料" : "小票列表" }}</h2>
      <small>共 {{ results.length }} {{ customers ? "人" : "张" }}</small>
      <div class="grow"></div>
      <input
        type="search"
        v-model="query"
        :placeholder="
          customers
            ? '姓名、手机号、顾客编号'
            : '小票号、顾客、商品、收银员或流水号'
        "
        aria-label="搜索记录"
      />
      <button
        aria-label="刷新记录"
        @click="refresh().catch((e) => notify(e.message))"
      >
        <RefreshCw />
      </button>
      <button v-if="customers" class="primary" @click="show('新增顾客')">
        <Plus />新增顾客
      </button>
    </div>
    <div v-if="!customers" class="filters">
      <button v-if="selected" class="green" @click="person = 0">
        <UserRound />{{ selected.Name }} ×
      </button>
      <input
        type="date"
        v-model="from"
        aria-label="起始日期"
        :max="until"
      />至<input
        type="date"
        v-model="until"
        aria-label="结束日期"
        :min="from"
      />
      <select v-model="method" aria-label="收款方式">
        <option value="">全部收款方式</option>
        <option v-for="m in ['现金', '微信', '支付宝', '银行卡']" :key="m">
          {{ m }}
        </option>
      </select>
      <select v-model="status" aria-label="订单状态">
        <option value="">全部状态</option>
        <option>已完成</option>
        <option>退款待确认</option>
        <option>已退款</option>
      </select>
      <button class="green" @click="clear">重置</button>
    </div>
    <small
      >{{ s.Me.Admin ? "全店" : "仅本人经手"
      }}{{
        customers ? "消费统计 · 已排除退款" : "小票 · 按销售日期筛选"
      }}</small
    >
    <div class="scroll" ref="list">
      <table v-if="customers" class="people">
        <thead>
          <tr>
            <th>顾客 / 编号</th>
            <th>手机号</th>
            <th>积分</th>
            <th>消费次数</th>
            <th>消费金额</th>
            <th>最近消费</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in rows" :key="a.ID">
            <td>
              <b>{{ a.Name }}</b> <small>#{{ a.ID }}</small>
            </td>
            <td>{{ a.Phone }}</td>
            <td>{{ a.Points }}</td>
            <td>{{ totals.get(a.ID)?.count || 0 }}</td>
            <td>{{ money(totals.get(a.ID)?.sum || 0) }}</td>
            <td>{{ totals.has(a.ID) ? date(totals.get(a.ID).last) : "—" }}</td>
            <td>
              <div class="ops">
                <button @click="show('编辑顾客', { ...a })">编辑资料</button>
                <button @click="receipts(a)">消费记录</button>
                <button v-if="!admin" @click="emit('attach', a.ID)">
                  <ShoppingCart :size="16" />关联收银
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <table v-else>
        <thead>
          <tr>
            <th>小票号</th>
            <th>销售时间</th>
            <th>顾客</th>
            <th>收银员</th>
            <th>收款方式</th>
            <th>金额</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="o in rows" :key="o.ID" @click="detail(o)">
            <td>
              <b>#{{ o.ID }}</b>
            </td>
            <td>{{ date(o.At) }}</td>
            <td>{{ profiles.get(o.MemberID)?.Name || "散客" }}</td>
            <td>{{ o.Staff }}</td>
            <td>{{ o.Method }}</td>
            <td>{{ money(o.Total) }}</td>
            <td>
              <span class="order-state" :class="{ refunded: o.Refund }">{{
                o.Refund ? "已退款" : o.RefundNo ? "退款待确认" : "已完成"
              }}</span>
            </td>
            <td>
              <div class="ops">
                <button>查看详情</button
                ><button @click.stop="detail(o, true)">
                  <Printer :size="16" />补打
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-if="!results.length" class="empty">
        {{ customers ? "暂无符合条件的顾客" : "暂无符合条件的订单" }}
      </p>
    </div>
    <div class="pages" v-if="pages > 1">
      <button :disabled="index === 1" @click="index--">上一页</button
      >{{ index }} / {{ pages
      }}<button :disabled="index === pages" @click="index++">下一页</button>
    </div>
  </main>
</template>
<style scoped>
.records {
  gap: 14px;
}
.filters,
.ops,
.pages {
  display: flex;
  align-items: center;
  gap: 6px;
}
.filters {
  flex-wrap: wrap;
}
.filters input,
.filters select {
  width: auto;
  padding: 8px;
  max-width: 100%;
}
.filters button {
  background: var(--light);
}
.pages {
  justify-content: flex-end;
}
.ops button {
  padding: 7px;
}
th {
  position: sticky;
  top: 0;
}
td {
  padding: 11px 14px;
}
@media (max-width: 760px) {
  .records {
    gap: 8px;
  }
  .records .row input {
    order: 4;
    width: 100%;
    padding: 7px;
  }
  .records .row button {
    padding: 6px;
    font-size: 13px;
  }
  .filters input,
  .filters select {
    padding: 5px;
    font-size: 12px;
  }
  thead {
    display: none;
  }
  table,
  tbody {
    display: block;
  }
  tr {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px 12px;
    border-bottom: 1px solid var(--line);
    padding: 10px 0;
  }
  td {
    display: block;
    border: none;
    padding: 0;
    white-space: normal;
    overflow-wrap: anywhere;
  }
  td:last-child {
    width: 100%;
  }
  table:first-child td {
    font-size: 13px;
  }
  .people td:nth-child(3)::before {
    content: "积分 ";
  }
  .people td:nth-child(4)::after {
    content: " 次消费";
  }
  .people td:nth-child(6)::before {
    content: "最近消费 ";
  }
  .ops {
    flex-wrap: wrap;
  }
}
</style>
