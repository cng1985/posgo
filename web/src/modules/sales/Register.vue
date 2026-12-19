<script setup>
import { computed, ref, watch, onMounted, onUnmounted } from "vue";
import {
  Search,
  ScanBarcode,
  Plus,
  Minus,
  Trash2,
  UserRoundPlus,
  ChevronRight,
  ShoppingBasket,
  Tags,
  PauseCircle,
  ClipboardList,
  CreditCard,
  X,
  Package,
  ShoppingCart,
  LayoutGrid,
  Check,
} from "lucide-vue-next";
import {
  state as s,
  money as yuan,
  cents,
  date,
  shift,
  show,
  notify,
  send,
  busy,
  page,
  modal,
} from "../../../../shared/store";
const q = ref(""),
  category = ref("全部"),
  search = ref(),
  panel = ref(""),
  variants = ref([]),
  filter = ref(""),
  mobile = ref(false);
const key = (s.value.Demo ? "demo-" : "live-") + s.value.Me.ID;
const blank = () => ({
  items: [],
  member: 0,
  discount: 0,
  note: "",
  ticket: crypto.getRandomValues(new Uint32Array(4)).join("-"),
});
const saved = JSON.parse(localStorage.getItem(key) || "{}");
const cart = ref(saved.cart || blank()),
  holds = ref(saved.holds || []);
watch(
  [cart, holds],
  () =>
    localStorage.setItem(
      key,
      JSON.stringify({ cart: cart.value, holds: holds.value }),
    ),
  { deep: true },
);
const available = computed(() => s.value.Products.filter((p) => !p.Hidden));
const cats = computed(() => [
  "全部",
  ...new Set(available.value.map((p) => p.Category)),
]);
const groups = computed(() => {
  const map = new Map();
  for (const p of available.value) {
    if (category.value != "全部" && category.value != p.Category) continue;
    if (
      ![p.Name, p.Code, p.Spec]
        .join(" ")
        .toLowerCase()
        .includes(q.value.trim().toLowerCase())
    )
      continue;
    if (!map.has(p.Name)) map.set(p.Name, []);
    map.get(p.Name).push(p);
  }
  return [...map.values()];
});
function pic(n) {
  return n
    ? {
        backgroundImage: "url('/catalog.png')",
        backgroundPosition:
          (((n - 1) % 4) * 100) / 3 +
          "% " +
          (Math.floor((n - 1) / 4) * 100) / 3 +
          "%",
      }
    : { background: "none" };
}
const items = computed(() => cart.value.items);
const count = computed(() => items.value.reduce((n, l) => n + l.Qty, 0));
const subtotal = computed(() =>
  items.value.reduce((n, l) => n + l.Qty * l.Price, 0),
);
const member = computed(() =>
  s.value.Members.find((a) => a.ID === cart.value.member),
);
const reduced = computed(() =>
  member.value ? Math.round((subtotal.value * 95) / 100) : subtotal.value,
);
const total = computed(() => reduced.value - cart.value.discount);
function add(p, delta = 1) {
  const row = items.value.find((l) => l.ID === p.ID);
  const qty = (row?.Qty || 0) + delta;
  if (
    delta > 0 &&
    qty > (available.value.find((a) => a.ID === p.ID)?.Stock || 0)
  )
    return notify("可售库存不足");
  if (!qty) items.value.splice(items.value.indexOf(row), 1);
  else if (row) row.Qty = qty;
  else items.value.push({ ...p, Qty: qty });
  panel.value = "";
}
function choose(g) {
  if (g.length === 1) add(g[0]);
  else {
    variants.value = g;
    panel.value = "选择规格";
  }
}
function scan() {
  const p = available.value.find((a) => a.Code === q.value.trim());
  if (p) {
    add(p);
    q.value = "";
    category.value = "全部";
  } else if (groups.value.length === 1) choose(groups.value[0]);
  else notify("请扫描条码或选择商品");
}
function hold() {
  if (!items.value.length) return notify("请先添加商品");
  holds.value.unshift({ ...cart.value, time: new Date() });
  cart.value = blank();
  notify("已挂单");
}
function take(i) {
  const a = holds.value.splice(i, 1)[0];
  if (items.value.length) hold();
  cart.value = a;
  panel.value = "";
}
const discount = ref(0),
  method = ref("现金"),
  paid = ref(0);
function checkout() {
  if (!items.value.length) return notify("请先选择商品");
  if (!shift.value) {
    show("开班", { amount: 0 });
    return;
  }
  if (total.value <= 0) return notify("请调整优惠金额");
  paid.value = total.value / 100;
  method.value = "现金";
  panel.value = "结算收银";
}
function pay() {
  const a = cart.value;
  send(
    "sale",
    {
      Items: a.items,
      MemberID: a.member,
      Discount: a.discount,
      Note: a.note,
      Total: total.value,
      Paid: method.value === "现金" ? cents(paid.value) : total.value,
      Method: method.value,
      Ticket: a.ticket,
    },
    (id) => {
      cart.value = blank();
      panel.value = "";
      mobile.value = false;
      show(
        "收款成功",
        s.value.Orders.find((o) => o.ID === id),
      );
    },
  );
}
function shortcut(e) {
  if (page.value !== "收银台" || modal.value) return;
  if (e.key === "Escape") panel.value = "";
  if (panel.value) return;
  if (e.key === "F2") {
    e.preventDefault();
    search.value.focus();
  }
  if (e.key === "F8") {
    e.preventDefault();
    checkout();
  }
}
onMounted(() => window.addEventListener("keydown", shortcut));
onUnmounted(() => window.removeEventListener("keydown", shortcut));
</script>
<template>
  <main class="register">
    <section class="catalog">
      <div class="search">
        <Search /><input
          ref="search"
          v-model="q"
          placeholder="搜索商品名称 / SKU 条码 / 规格"
          @keydown.enter="scan"
          type="search"
        /><kbd>F2</kbd
        ><button
          aria-label="扫码输入"
          @click="
            search.focus();
            notify('请使用扫码枪输入条码并回车');
          "
        >
          <ScanBarcode :size="24" />
        </button>
      </div>
      <div class="cats">
        <button
          v-for="a in cats"
          :class="{ selected: a === category }"
          @click="category = a"
        >
          <LayoutGrid v-if="a === '全部'" :size="16" />{{ a }}
        </button>
      </div>
      <div class="products">
        <button
          v-for="g in groups"
          :key="g[0].Name"
          class="product"
          @click="choose(g)"
          :disabled="!g.some((p) => p.Stock)"
        >
          <span class="pic" :style="pic(g[0].Pic)"
            ><Package v-if="!g[0].Pic"
          /></span>
          <strong>{{ g[0].Name }}</strong>
          <small
            >{{ g.length > 1 ? g.length + " 种规格" : g[0].Spec }} · 库存
            {{ g.reduce((n, p) => n + p.Stock, 0) }}</small
          >
          <div class="row">
            <b
              >{{ yuan(Math.min(...g.map((p) => p.Price)))
              }}<small v-if="g.length > 1"> 起</small></b
            ><span class="add"><Plus :size="19" /></span>
          </div>
        </button>
        <p v-if="!groups.length" class="empty">没有匹配的商品</p>
      </div>
    </section>
    <button class="mobile primary" @click="mobile = true">
      <ShoppingCart />查看购物车 ({{ count }})　{{ yuan(total) }}
    </button>
    <aside class="panel cart" :class="{ visible: mobile }">
      <div class="row">
        <h2>
          当前订单 <span class="badge">{{ count }}</span>
        </h2>
        <button class="quiet" @click="panel = '清空订单'" :disabled="!count">
          <Trash2 :size="16" />清空</button
        ><button class="mobile" @click="mobile = false"><X /></button>
      </div>
      <button
        class="member"
        @click="
          filter = '';
          panel = '关联会员';
        "
      >
        <UserRoundPlus />{{
          member ? member.Name + " · " + member.Phone : "添加会员"
        }}
        <div class="grow"></div>
        <small>会员享 9.5 折</small><ChevronRight :size="16" />
      </button>
      <div class="lines">
        <div class="empty basket" v-if="!items.length">
          <span><ShoppingBasket :size="45" stroke-width="1.5" /></span
          ><strong>购物车为空</strong><small>点击商品或扫描条码添加</small>
        </div>
        <div class="line cartline" v-for="l in items" :key="l.ID">
          <span class="pic" :style="pic(l.Pic)"><Package v-if="!l.Pic" /></span>
          <div class="grow">
            <strong>{{ l.Name }}</strong><small
              >{{ yuan(l.Price) }} / {{ l.Spec }}</small
            >
          </div>
          <div class="step">
            <button @click="add(l, -1)"><Minus /></button>{{ l.Qty
            }}<button @click="add(l)"><Plus /></button>
          </div>
          <b>{{ yuan(l.Qty * l.Price) }}</b>
        </div>
      </div>
      <div class="actions">
        <button @click="hold"><PauseCircle />挂单</button
        ><button @click="panel = '取单'">
          <ClipboardList />取单 ({{ holds.length }})</button
        ><button
          @click="
            discount = cart.discount / 100;
            panel = '订单优惠';
          "
        >
          <Tags />优惠
        </button>
      </div>
      <div class="summary">
        <div class="row">
          商品小计（{{ count }} 件）<b>{{ yuan(subtotal) }}</b>
        </div>
        <div class="row">
          优惠合计<span class="green">- {{ yuan(subtotal - total) }}</span>
        </div>
      </div>
      <div class="row due">
        应收金额<b>{{ yuan(total) }}</b>
      </div>
      <button class="primary checkout" @click="checkout">
        <CreditCard :size="23" />结算收银 <kbd>F8</kbd>
      </button>
    </aside>
    <div v-if="panel" class="overlay" @click.self="panel = ''">
      <div class="dialog panel" role="dialog">
        <div class="row">
          <h2>{{ panel }}</h2>
          <button @click="panel = ''"><X /></button>
        </div>
        <template v-if="panel === '选择规格'"
          ><h3>{{ variants[0].Name }}</h3>
          <button
            class="option"
            v-for="p in variants"
            @click="add(p)"
            :disabled="!p.Stock"
          >
            {{ p.Spec }} · 库存 {{ p.Stock }}<b>{{ yuan(p.Price) }}</b>
          </button></template
        >
        <template v-if="panel === '清空订单'"
          ><p>清空本单所有商品、会员和优惠？</p>
          <button
            class="primary"
            @click="
              cart = blank();
              panel = '';
            "
          >
            确认清空
          </button></template
        >
        <template v-if="panel === '取单'"
          ><p>取单时自动挂起当前订单</p>
          <p v-if="!holds.length" class="empty">暂无挂单</p>
          <button v-for="(a, i) in holds" class="option" @click="take(i)">
            {{ date(a.time) }} · {{ a.items[0].Name }} 等
            {{ a.items.length }} 款<ChevronRight /></button
        ></template>
        <template v-if="panel === '关联会员'"
          ><input placeholder="输入手机号或姓名" v-model="filter" /><button
            v-for="a in s.Members.filter((v) =>
              (v.Phone + v.Name).includes(filter),
            )"
            class="option"
            @click="
              cart.member = a.ID;
              panel = '';
            "
          >
            {{ a.Name }} <span>{{ a.Phone }}</span></button
          ><button
            v-if="member"
            @click="
              cart.member = 0;
              panel = '';
            "
          >
            取消关联</button
          ><button
            class="primary"
            @click="
              panel = '';
              show('新增会员', {
                Phone: filter,
                attach: (id) => (cart.member = id),
              });
            "
          >
            新增会员
          </button></template
        >
        <form
          v-if="panel === '订单优惠'"
          @submit.prevent="
            cart.discount = cents(discount);
            panel = '';
          "
        >
          <label
            >整单减免（元）<input
              type="number"
              step=".01"
              min="0"
              v-model="discount"
              required
          /></label>
          <p>会员优惠后 {{ yuan(reduced) }}</p>
          <button class="primary">确认优惠</button>
        </form>
        <form v-if="panel === '结算收银'" @submit.prevent="pay">
          <div class="row due">
            应收金额<b>{{ yuan(total) }}</b>
          </div>
          <div class="actions">
            <button
              type="button"
              v-for="a in ['现金', '微信', '支付宝', '银行卡']"
              :class="{ selected: method === a }"
              @click="method = a"
            >
              {{ a }}
            </button>
          </div>
          <template v-if="method === '现金'"
            ><label
              >实收（元）<input
                type="number"
                step=".01"
                :min="total / 100"
                v-model="paid"
                required
            /></label>
            <p>找零 {{ yuan(cents(paid) - total) }}</p></template
          >
          <p v-else>请先核对外部收款凭证。此操作仅记账，不会发起扣款。</p>
          <label>订单备注<input v-model="cart.note" maxlength="200" /></label>
          <button class="primary" :disabled="busy">
            {{ method === "现金" ? "确认收款" : "已到账，确认记账" }}
          </button>
        </form>
      </div>
    </div>
  </main>
</template>
