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
  api,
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
  choice: { Manual: [], Gifts: {} },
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

const quote = ref(null),
  pricing = ref(false),
  failure = ref(""),
  coupon = ref(""),
  retry = ref(0);
const total = computed(() => quote.value?.Total ?? 0);
const hits = computed(() => quote.value?.Result.Hits || []);
const giftCount = computed(
  () => quote.value?.Gifts?.reduce((n, l) => n + l.Qty, 0) || 0,
);
const preview = computed(() =>
  pricing.value ? "计算中…" : failure.value ? "待核对" : yuan(total.value),
);
function promotions() {
  if (!count.value) return notify("请先选择商品");
  cart.value.choice ??= { Manual: [], Gifts: {} };

  panel.value = "促销明细";
  retry.value++;
}
function selectGift(a) {
  const gifts = cart.value.choice.Gifts;
  if (gifts[a.Campaign] === a.SKU) delete gifts[a.Campaign];
  else gifts[a.Campaign] = a.SKU;
}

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
const request = computed(() => ({
  Items: items.value.map(({ ID, Qty, Price }) => ({ ID, Qty, Price })),
  MemberID: cart.value.member,
  Discount: cart.value.discount,
  Method: method.value,
  Choice: {
    Manual: [...(cart.value.choice?.Manual || [])],
    Gifts: { ...cart.value.choice?.Gifts },
    Coupon: coupon.value.trim(),
  },
}));
watch(
  [request, retry, s],
  (_, old, clean) => {
    const ctrl = new AbortController();
    quote.value = null;
    failure.value = "";
    pricing.value = !!count.value;
    if (!count.value) {
      coupon.value = "";
      if (cart.value.choice) delete cart.value.choice;
      return;
    }
    const timer = setTimeout(async () => {
      try {
        const value = await api("promotions/quote", request.value, {
          signal: ctrl.signal,
        });
        if (!ctrl.signal.aborted) {
          quote.value = value;
          if (panel.value === "结算收银") paid.value = value.Total / 100;
        }
      } catch (e) {
        if (!ctrl.signal.aborted) failure.value = e.message;
      } finally {
        if (!ctrl.signal.aborted) pricing.value = false;
      }
    }, 60);
    clean(() => {
      clearTimeout(timer);
      ctrl.abort();
    });
  },
  { immediate: true },
);
watch(cart, () => {
  coupon.value = "";
  method.value = "现金";
});
function checkout() {
  if (!items.value.length) return notify("请先选择商品");
  if (!shift.value) {
    show("开班", { amount: 0 });
    return;
  }
  panel.value = "结算收银";
  retry.value++;
}
function pay() {
  if (!quote.value || pricing.value) return notify("请等待有效报价");
  const a = cart.value;
  send(
    "sale",
    {
      Items: request.value.Items,
      Stamp: quote.value.Stamp,
      Choice: request.value.Choice,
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
    () => {
      retry.value++;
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
      <ShoppingCart />查看购物车 ({{ count }})　{{ preview }}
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
      <button
        v-if="count"
        class="promoLink"
        aria-label="促销明细"
        @click="promotions"
      >
        <Tags /><span>{{
          failure
            ? "促销需核对"
            : hits.length
              ? hits.map((h) => h.Name).join(" · ")
              : "促销 / 现金券"
        }}</span>
        <b v-if="quote?.Offers?.length">{{
          giftCount ? "换购 " + giftCount + " 件" : "可选赠品"
        }}</b>
        <b v-else-if="quote?.Result.Savings"
          >−{{ yuan(quote.Result.Savings) }}</b
        >
        <ChevronRight />
      </button>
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
          商品小计（{{ count + giftCount }} 件）<b>{{
            yuan(quote?.Subtotal ?? subtotal)
          }}</b>
        </div>
        <div class="row">
          优惠合计<span class="green">{{
            quote ? "− " + yuan(quote.Subtotal - total) : count ? "—" : "¥0.00"
          }}</span>
        </div>
      </div>
      <div class="row due">
        应收金额<b>{{ preview }}</b>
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
          <p>商品原价 {{ yuan(subtotal) }} · 人工减免最后扣除</p>
          <button class="primary">确认优惠</button>
        </form>
        <template v-if="panel === '促销明细'">
          <p>
            按{{ method }}结算 · {{ member ? "会员" : "普通顾客" }} · 应收
            {{ preview }}
          </p>
          <div class="row">
            <input
              v-model.trim="coupon"
              placeholder="输入现金券码"
              maxlength="48"
            /><button @click="coupon = ''">清除</button>
          </div>
          <small>现金券限用一次，不找零。换单不保留券码。</small>
          <p v-if="failure" class="warn">{{ failure }}</p>
          <button
            v-if="failure"
            class="option"
            @click="
              cart.choice = { Manual: [], Gifts: {} };
              coupon = '';
              retry++;
            "
          >
            清除手选与换购，重新试算
          </button>
          <template v-if="quote">
            <h3>适用活动</h3>
            <p v-if="!quote.Options?.length">
              当前时段、顾客和收款方式下暂无活动。
            </p>
            <div class="line" v-for="a in quote.Options" :key="a.ID">
              <div class="row">
                <strong>{{ a.Name }}</strong
                ><label class="toggle" v-if="a.Manual"
                  ><input
                    type="checkbox"
                    :value="a.ID"
                    v-model="cart.choice.Manual"
                  />手选</label
                ><small v-else>自动</small>
              </div>
              <span v-if="hits.some((h) => h.ID === a.ID)" class="green"
                >已参与 · 优惠
                {{ yuan(hits.find((h) => h.ID === a.ID).Saving) }}</span
              >
              <small v-else>{{
                a.Manual && !cart.choice.Manual.includes(a.ID)
                  ? "未选择"
                  : "未达门槛或已有优先活动"
              }}</small>
              <button
                v-for="g in quote.Offers?.filter((g) => g.Campaign === a.ID)"
                class="option"
                :class="{ selected: cart.choice.Gifts[a.ID] === g.SKU }"
                @click="selectGift(g)"
              >
                {{ g.Name }} × {{ g.Qty }} ·
                {{ g.Total ? yuan(g.Total) + " 合计" : "免费赠送"
                }}<Check v-if="cart.choice.Gifts[a.ID] === g.SKU" /><Plus
                  v-else
                />
              </button>
            </div>
            <p v-if="quote.Result.Credit">
              用券抵扣 {{ yuan(quote.Result.Credit) }}
            </p>
            <p v-if="quote.Result.Points">赠 {{ quote.Result.Points }} 积分</p>
            <p v-if="quote.Result.Issued">
              赠 {{ yuan(quote.Result.Issued) }} 现金券
            </p>
            <p v-if="quote.Result.NoRefund" class="warn">活动订单不可退款</p>
          </template>
          <button class="primary" @click="panel = ''">完成</button>
        </template>
        <form v-if="panel === '结算收银'" @submit.prevent="pay">
          <div class="row due">
            应收金额<b>{{ preview }}</b>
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
                :disabled="pricing || !quote"
                :min="total / 100"
                v-model="paid"
                required
            /></label>
            <p>找零 {{ yuan(cents(paid) - total) }}</p></template
          >
          <p v-else>请先核对外部收款凭证。此操作仅记账，不会发起扣款。</p>
          <label>订单备注<input v-model="cart.note" maxlength="200" /></label>
          <button class="primary" :disabled="busy || pricing || !quote">
            {{ method === "现金" ? "确认收款" : "已到账，确认记账" }}
          </button>
        </form>
      </div>
    </div>
  </main>
</template>
<style scoped>
.promoLink {
  background: #fff5e5;
  color: #975300;
  justify-content: space-between;
  margin: 6px 0 10px;
  flex-shrink: 0;
}
.promoLink span {
  flex: 1;
  text-align: left;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.dialog .toggle {
  display: flex;
  align-items: center;
  flex: none;
  margin: 0;
}
.toggle input {
  width: 17px;
  height: 17px;
  accent-color: var(--g);
}
.dialog > .row input {
  flex: 1;
}
.dialog h3 {
  margin-top: 14px;
}
.dialog form > div:not(.row) {
  margin: 10px 0;
}
@media (max-height: 670px) {
  .cart {
    overflow: auto;
  }
  .lines {
    min-height: 90px;
  }
  .summary {
    padding: 6px 0;
  }
}
</style>
