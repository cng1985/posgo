<script setup>
import { ref, computed, watch } from "vue";
import { ElSelect, ElOption, ElPagination, ElSwitch } from "element-plus";
import {
  Plus,
  Tags,
  X,
  TicketPercent,
  Gift,
  Layers3,
  RefreshCw,
  Trash2,
} from "lucide-vue-next";
import { state as s, api, notify } from "../../../../shared/store";
const whole = {
  reduce: "满额立减",
  discount: "满额折扣",
  exchange: "满额赠品 / 换购",
  voucher: "满额赠现金券",
  credit: "满购额度",
};
const bundle = {
  rate: "满件折扣",
  bundle: "捆绑价",
  unit: "每件优惠价",
  minus: "满件立减",
  gift: "买高赠低",
  rank: "逐件折扣",
};
const labels = { ...whole, ...bundle };
const list = ref([]),
  query = ref(""),
  index = ref(1),
  total = ref(0),
  loading = ref(false),
  failed = ref(""),
  rev = ref(0),
  saving = ref(false),
  edit = ref(null),
  confirm = ref(null);
watch(query, () => (index.value = 1));
watch(
  [query, index, rev, s],
  (_, prev, clean) => {
    const ctrl = new AbortController();
    loading.value = true;
    failed.value = "";
    const timer = setTimeout(async () => {
      try {
        const p = await api(
          "promotions/search",
          { page: index.value, size: 20, Keyword: query.value },
          { signal: ctrl.signal, paged: true },
        );
        if (!ctrl.signal.aborted) {
          list.value = p.data;
          total.value = p.total;
        }
      } catch (e) {
        if (!ctrl.signal.aborted) failed.value = e.message;
      } finally {
        if (!ctrl.signal.aborted) loading.value = false;
      }
    }, 100);
    clean(() => {
      clearTimeout(timer);
      ctrl.abort();
    });
  },
  { immediate: true },
);
const date = (days = 0) =>
  new Date(Date.now() + 28800000 + days * 86400000).toISOString().slice(0, 10);
const r = computed(() => edit.value?.Rule);
const isOrder = computed(() => r.value.Kind in whole);
const isRate = computed(
  () =>
    ["rate", "discount", "rank"].includes(r.value.Kind) ||
    (r.value.Kind === "gift" && r.value.GiftRate),
);
const scope = ref("all");
const tier = (Min = 100, Value = 10) => ({
  Min,
  Value,
  Extra: 0,
  Gifts: [],
  GiftQty: 1,
  GiftPrice: 0,
});
const seed = [
  {
    name: "满 298 减 50",
    icon: TicketPercent,
    kind: "reduce",
    tiers: [tier(298, 50)],
  },
  {
    name: "2 件 8 折，3 件 7 折再减 5",
    icon: Layers3,
    kind: "rate",
    tiers: [tier(2, 8), { ...tier(3, 7), Extra: 5 }],
  },
  {
    name: "买 3 送 1 · 低价免费",
    icon: Gift,
    kind: "gift",
    tiers: [tier(1, 0)],
  },
];
function open(preset) {
  scope.value = "all";
  edit.value = {
    ID: "0",
    Version: 0,
    Rule: {
      Name: preset?.name || "",
      Kind: preset?.kind || "reduce",
      Start: date(),
      End: date(29),
      From: "",
      Until: "",
      Days: [],
      Priority: 5,
      Methods: [],
      Audience: "all",
      Members: [],
      Categories: [],
      SKUs: [],
      Group: "any",
      Manual: false,
      NoRefund: false,
      Enabled: true,
      Multiplier: 0,
      GiftThreshold: 0,
      GiftBefore: false,
      GiftStrict: false,
      Buy: 3,
      Free: 1,
      Tail: 5,
      Stack: false,
      Cycle: false,
      VIPFirst: false,
      GiftRate: false,
      Cumulative: false,
      Tiers: structuredClone(preset?.tiers || [tier()]),
    },
  };
}
function resetKind() {
  const a = r.value;
  Object.assign(a, {
    Cumulative: false,
    VIPFirst: false,
    Group: "any",
    GiftRate: false,
    Cycle: false,
    Tiers:
      a.Kind === "rank"
        ? [tier(1, 9), tier(2, 8), tier(3, 7)]
        : [
            tier(
              isOrder.value ? 100 : a.Kind === "gift" ? 1 : 2,
              isRate.value ? 8 : ["gift", "exchange"].includes(a.Kind) ? 0 : 10,
            ),
          ],
  });
}
function load(row) {
  const copy = JSON.parse(JSON.stringify(row)),
    a = copy.Rule;
  copy.Rule = {
    ...a,
    GiftThreshold: a.GiftThreshold / 100,
    Tail: a.Tail / 1000,
    Tiers: a.Tiers.map((t) => ({
      ...t,
      Min: t.Min / (a.Kind in whole ? 100 : 1),
      Value:
        t.Value /
        (["rate", "discount", "rank"].includes(a.Kind) ||
        (a.Kind === "gift" && a.GiftRate)
          ? 1000
          : 100),
      Extra: t.Extra / 100,
      GiftPrice: t.GiftPrice / 100,
      Gifts: t.Gifts || [],
    })),
  };
  scope.value = a.SKUs?.length
    ? "sku"
    : a.Categories?.length
      ? "category"
      : "all";
  edit.value = copy;
}
function addTier() {
  const a = r.value;
  const prev = a.Tiers.at(-1);
  a.Tiers.push(tier(prev.Min + (isOrder.value ? 100 : 1), prev.Value));
}
async function persist(data) {
  if (saving.value) return;
  saving.value = true;
  try {
    await api("promotions/save", data);
    edit.value = confirm.value = null;
    notify("促销方案已保存");
    rev.value++;
  } catch (e) {
    notify(e.message);
  } finally {
    saving.value = false;
  }
}
function save() {
  const a = JSON.parse(JSON.stringify(r.value));
  if (scope.value !== "sku") a.SKUs = [];
  if (scope.value !== "category") a.Categories = [];
  if (scope.value !== "all" && !(a.SKUs?.length || a.Categories?.length))
    return notify("请指定参加活动的商品");
  if (a.Group === "different" && !a.SKUs.length)
    return notify("不同商品组合须指定 SKU");
  if (a.Audience !== "member") a.Members = [];
  a.Tail = Math.round(a.Tail * 1000);
  a.GiftThreshold = Math.round(a.GiftThreshold * 100);
  a.Tiers = a.Tiers.map((t) => ({
    ...t,
    Min:
      a.Group === "different"
        ? a.SKUs.length
        : Math.round(t.Min * (isOrder.value ? 100 : 1)),
    Value: Math.round(t.Value * (isRate.value ? 1000 : 100)),
    Extra: Math.round(t.Extra * 100),
    GiftPrice: Math.round(t.GiftPrice * 100),
  }));
  persist({ ID: edit.value.ID, Version: edit.value.Version, Rule: a });
}
function describe(a) {
  if (a.Kind === "gift") return "买 " + a.Buy + " 赠 " + a.Free;
  if (a.Kind === "rank")
    return a.Tiers.map((t) => t.Value / 1000 + " 折").join(" / ");
  return a.Tiers.map((t) => {
    const prefix =
      "满 " + (a.Kind in whole ? t.Min / 100 + " 元" : t.Min + " 件");
    const value = ["discount", "rate"].includes(a.Kind)
      ? t.Value / 1000 + " 折"
      : a.Kind === "exchange"
        ? "换购"
        : t.Value / 100 + " 元";
    return prefix + " · " + value + (t.Extra ? " 再减 " + t.Extra / 100 : "");
  }).join("，");
}
const skuLabel = (p) =>
  p.Name + " · " + p.Spec + " · " + p.Code + (p.Hidden ? "（下架）" : "");
</script>
<template>
  <main class="listing panel promos">
    <div class="row">
      <h2>促销管理</h2>
      <div class="grow" />
      <input placeholder="搜索活动名称" v-model.trim="query" /><button
        aria-label="刷新促销"
        @click="rev++"
      >
        <RefreshCw /></button
      ><button class="primary" @click="open()"><Plus />新建活动</button>
    </div>
    <div class="templates">
      <button v-for="p in seed" :key="p.kind" @click="open(p)">
        <component :is="p.icon" /><span
          ><small>使用模板 · {{ labels[p.kind] }}</small
          ><strong>{{ p.name }}</strong></span
        ><Plus />
      </button>
    </div>
    <div class="scroll">
      <p class="empty" v-if="failed">
        {{ failed }} <button @click="rev++">重新加载</button>
      </p>
      <p class="empty" v-else-if="loading">正在加载活动…</p>
      <div class="empty" v-else-if="!list.length">
        <Tags />
        <h3>{{ query ? "未找到活动" : "尚未创建促销活动" }}</h3>
        <p>从模板开始，或新建自定义方案。</p>
      </div>
      <table v-else>
        <thead>
          <tr>
            <th>活动名称</th>
            <th>优惠规则</th>
            <th>有效日期 · 北京时间</th>
            <th>优先级</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in list" :key="p.ID">
            <td>
              <strong>{{ p.Rule.Name }}</strong><small
                >#{{ p.ID }} · {{ p.Rule.Manual ? "手动选择" : "自动参与" }} ·
                {{ p.Rule.Stack ? "可叠加" : "不叠加" }}</small
              >
            </td>
            <td class="desc">
              {{ labels[p.Rule.Kind] }}<small>{{ describe(p.Rule) }}</small>
            </td>
            <td>
              {{ p.Rule.Start }} 至 {{ p.Rule.End
              }}<small
                >{{ p.Rule.From ? p.Rule.From + "–" + p.Rule.Until : "全天" }} ·
                {{
                  p.Rule.Audience === "all"
                    ? "所有顾客"
                    : p.Rule.Audience === "member"
                      ? "会员"
                      : "普通顾客"
                }}</small
              >
            </td>
            <td>{{ p.Rule.Priority }}</td>
            <td>
              <b :class="{ green: p.Rule.Enabled }">{{
                !p.Rule.Enabled
                  ? "已停用"
                  : p.Rule.Start > date()
                    ? "未开始"
                    : date() > p.Rule.End
                      ? "已结束"
                      : "已启用"
              }}</b>
            </td>
            <td>
              <div class="row">
                <button @click="load(p)">编辑</button
                ><button @click="confirm = p">
                  {{ p.Rule.Enabled ? "停用" : "启用" }}
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <el-pagination
      v-if="total > 20"
      v-model:current-page="index"
      layout="total,prev,pager,next"
      :total="total"
      :page-size="20"
    />
    <div v-if="confirm" class="overlay">
      <div class="dialog panel">
        <h2>确认{{ confirm.Rule.Enabled ? "停用" : "启用" }}活动？</h2>
        <p>{{ confirm.Rule.Name }} · 已完成订单不受影响。</p>
        <div class="row">
          <button @click="confirm = null">取消</button
          ><button
            class="primary"
            :disabled="saving"
            @click="
              persist({
                ...confirm,
                Rule: { ...confirm.Rule, Enabled: !confirm.Rule.Enabled },
              })
            "
          >
            确定
          </button>
        </div>
      </div>
    </div>
    <div v-if="edit" class="overlay">
      <form class="panel editor" role="dialog" @submit.prevent="save">
        <div class="row">
          <h2>{{ edit.Version ? "编辑活动" : "新建活动" }}</h2>
          <button type="button" aria-label="关闭" @click="edit = null">
            <X />
          </button>
        </div>
        <div class="body">
          <div class="grid">
            <label
              >活动名称<input
                required
                maxlength="80"
                v-model.trim="r.Name"
                placeholder="例如 周末水果满减"
            /></label>
            <label
              >促销类型<select
                v-model="r.Kind"
                @change="resetKind"
                :disabled="!!edit.Version"
              >
                <optgroup label="整单促销">
                  <option v-for="(title, k) in whole" :value="k">
                    {{ title }}
                  </option>
                </optgroup>
                <optgroup label="捆绑促销">
                  <option v-for="(title, k) in bundle" :value="k">
                    {{ title }}
                  </option>
                </optgroup>
              </select></label
            >
            <label
              >起始日期<input required type="date" v-model="r.Start" /></label
            ><label
              >截止日期<input required type="date" v-model="r.End"
            /></label>
            <label
              >商品范围<select v-model="scope">
                <option value="all">全部商品</option>
                <option value="sku">指定 SKU</option>
                <option value="category">指定品类</option>
              </select></label
            >
            <label
              >适用顾客<select v-model="r.Audience">
                <option value="all">普通顾客和会员</option>
                <option value="guest">仅普通顾客</option>
                <option value="member">仅会员</option>
              </select></label
            >
            <el-select
              v-if="scope === 'sku'"
              multiple
              filterable
              placeholder="按商品名或条码选择 SKU"
              v-model="r.SKUs"
              ><el-option
                v-for="p in s.Products"
                :key="p.ID"
                :value="p.ID"
                :label="skuLabel(p)"
            /></el-select>
            <el-select
              v-if="scope === 'category'"
              multiple
              placeholder="选择品类"
              v-model="r.Categories"
              ><el-option
                v-for="a in new Set(s.Products.map((p) => p.Category))"
                :key="a"
                :value="a"
            /></el-select>
            <el-select
              v-if="r.Audience === 'member'"
              multiple
              filterable
              placeholder="指定会员，留空表示全部会员"
              v-model="r.Members"
              ><el-option
                v-for="m in s.Members"
                :key="m.ID"
                :value="m.ID"
                :label="m.Name + ' · ' + m.Phone"
            /></el-select>
          </div>
          <h3>{{ isOrder ? "整单" : "捆绑" }}规则</h3>
          <div class="grid" v-if="r.Kind === 'gift'">
            <label
              >购买件数<input
                type="number"
                required
                min="1"
                v-model="r.Buy" /></label
            ><label
              >赠送件数<input type="number" required min="1" v-model="r.Free"
            /></label>
            <label class="flag"
              ><input
                type="checkbox"
                v-model="r.GiftRate"
              />低价品使用折扣</label
            >
            <small>先将购买和赠送商品都加入购物车。</small>
          </div>
          <div v-else-if="r.Kind === 'rank'" class="grid">
            <label class="flag"
              ><input
                type="checkbox"
                v-model="r.Cycle"
              />按价格降序循环各档</label
            >
            <label v-if="!r.Cycle"
              >后续折扣（折）<input
                type="number"
                required
                min="0"
                max="10"
                step=".001"
                v-model="r.Tail"
            /></label>
          </div>
          <label v-else-if="!isOrder"
            >捆绑方式<select v-model="r.Group">
              <option value="any">任意商品组合</option>
              <option value="same">同一 SKU 分别计件</option>
              <option value="different">指定 SKU 各一件</option>
            </select></label
          >
          <div class="tier" v-for="(t, i) in r.Tiers" :key="i">
            <div class="row">
              <label v-if="r.Kind !== 'gift' && r.Group !== 'different'"
                >{{
                  isOrder
                    ? "满额（元）"
                    : r.Kind === "rank"
                      ? "第几件"
                      : "满件数"
                }}<input
                  type="number"
                  required
                  :disabled="r.Kind === 'rank'"
                  :min="isOrder ? 0.01 : 1"
                  :step="isOrder ? 0.01 : 1"
                  v-model="t.Min"
              /></label>
              <label v-if="r.Kind !== 'exchange'"
                >{{
                  isRate
                    ? "折扣（折）"
                    : {
                        voucher: "赠券面额",
                        reduce: "立减",
                        minus: "让利",
                        credit: "满购额度",
                        bundle: "组合总价",
                        gift: "低价品单价",
                        unit: "每件售价",
                      }[r.Kind] + "（元）"
                }}<input
                  required
                  type="number"
                  min="0"
                  :step="isRate ? 0.001 : 0.01"
                  :max="isRate ? 10 : 1000000"
                  v-model="t.Value"
              /></label>
              <label v-if="!isOrder && !['rank', 'gift'].includes(r.Kind)"
                >额外立减（元）<input
                  type="number"
                  required
                  min="0"
                  step=".01"
                  v-model="t.Extra"
              /></label>
              <button
                type="button"
                v-if="i > 0"
                @click="
                  r.Tiers.splice(i, 1);
                  if (r.Kind === 'rank')
                    r.Tiers.forEach((a, n) => (a.Min = n + 1));
                "
                aria-label="移除档位"
              >
                <Trash2 />
              </button>
            </div>
            <div class="row" v-if="!['rank', 'gift'].includes(r.Kind)">
              <el-select
                multiple
                filterable
                collapse-tags
                collapse-tags-tooltip
                v-model="t.Gifts"
                :placeholder="
                  ['exchange', 'credit'].includes(r.Kind)
                    ? '选择换购 SKU（必选）'
                    : '附加赠品 / 换购 SKU（可选）'
                "
                ><el-option
                  v-for="p in s.Products.filter((a) => !a.Hidden)"
                  :key="p.ID"
                  :value="p.ID"
                  :label="skuLabel(p)"
              /></el-select>
              <template v-if="t.Gifts.length"
                ><label
                  >换购数量<input
                    type="number"
                    required
                    min="1"
                    v-model="t.GiftQty" /></label
                ><label v-if="r.Kind !== 'credit'"
                  >换购单价（0 赠送）<input
                    required
                    type="number"
                    min="0"
                    step=".01"
                    v-model="t.GiftPrice" /></label
              ></template>
            </div>
          </div>
          <button
            type="button"
            v-if="r.Kind !== 'gift' && r.Group !== 'different'"
            class="green"
            @click="addTier"
          >
            <Plus />添加档位
          </button>
          <small v-if="!isOrder && !['gift', 'rank'].includes(r.Kind)"
            >单档按完整组数重复，多档按最高达标档计算。</small
          >
          <div class="flags">
            <label class="flag"
              ><input type="checkbox" v-model="r.Stack" />允许与{{
                isOrder ? "捆绑" : "整单"
              }}促销叠加</label
            >
            <label
              class="flag"
              v-if="['reduce', 'credit', 'voucher'].includes(r.Kind)"
              ><input type="checkbox" v-model="r.Cumulative" />累加让利</label
            >
            <label class="flag" v-if="isOrder"
              ><input
                type="checkbox"
                v-model="r.VIPFirst"
              />先会员打折再促销</label
            >
          </div>
          <div
            class="grid"
            v-if="!isOrder && r.Tiers.some((t) => t.Gifts.length)"
          >
            <label
              >换购金额门槛（元）<input
                type="number"
                step=".01"
                min="0"
                required
                v-model="r.GiftThreshold"
            /></label>
            <div>
              <label class="flag"
                ><input
                  type="checkbox"
                  v-model="r.GiftBefore"
                />按捆绑前原价判断（默认折后）</label
              >
              <label class="flag"
                ><input
                  type="checkbox"
                  v-model="r.GiftStrict"
                />必须超过门槛（默认含等于）</label
              >
            </div>
          </div>
          <h3>生效条件</h3>
          <div class="grid">
            <label
              >优先级（0 最高）<input
                type="number"
                min="0"
                max="9"
                required
                v-model="r.Priority"
            /></label>
            <label
              >会员积分倍率（0 不积分）<input
                required
                type="number"
                min="0"
                max="1000"
                v-model="r.Multiplier"
            /></label>
            <label
              >开始时间（北京时间，可选）<input type="time" v-model="r.From"
            /></label>
            <label
              >结束时间（北京时间，可选）<input type="time" v-model="r.Until"
            /></label>
            <el-select
              multiple
              v-model="r.Days"
              placeholder="每周有效日，默认每天"
              ><el-option
                v-for="(v, i) in ['日', '一', '二', '三', '四', '五', '六']"
                :value="i"
                :label="'周' + v"
            /></el-select>
            <el-select
              multiple
              v-model="r.Methods"
              placeholder="收款方式，默认不限"
              ><el-option
                v-for="v in ['现金', '微信', '支付宝', '银行卡']"
                :value="v"
            /></el-select>
          </div>
          <div class="flags">
            <label class="flag"
              ><input type="checkbox" v-model="r.Manual" />仅收银员手选</label
            ><label class="flag"
              ><input type="checkbox" v-model="r.NoRefund" />禁止整单退款</label
            >
          </div>
        </div>
        <div class="row">
          <el-switch v-model="r.Enabled" active-text="启用活动" /><button
            class="primary"
            :disabled="saving"
          >
            保存活动
          </button>
        </div>
      </form>
    </div>
  </main>
</template>
<style scoped>
.templates,
.flags {
  display: flex;
  gap: 14px;
  flex-wrap: wrap;
}
.templates button {
  flex: 1;
  min-width: 200px;
  justify-content: space-between;
  text-align: left;
  background: #f3faf7;
  color: var(--g);
  padding: 16px;
  border: 1px solid #dcefe5;
}
.templates button:hover {
  border-color: var(--g);
}
.templates span {
  flex: 1;
}
.promos small {
  display: block;
}
.desc {
  max-width: 310px;
  white-space: normal;
}
.editor {
  width: min(760px, 96vw);
  height: min(840px, 94dvh);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.editor > .row {
  padding: 14px 22px;
  border-block: 1px solid var(--line);
}
.body {
  padding: 20px;
  overflow: auto;
  flex: 1;
}
.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.editor label {
  min-width: 0;
  display: grid;
  gap: 5px;
  flex: 1;
}
.editor input {
  width: 100%;
}
.editor h3 {
  margin: 20px 0 10px;
}
.tier {
  background: #f5f8f7;
  padding: 12px;
  border-radius: 10px;
  margin: 10px 0;
}
.tier .row + .row,
.flags {
  margin-top: 14px;
}
.tier .el-select {
  flex: 2;
  min-width: 140px;
}
.editor .flag {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: initial;
}
.flag input {
  width: 16px;
  height: 16px;
  accent-color: var(--g);
}
@media (max-width: 680px) {
  .templates {
    display: none;
  }
  .grid {
    grid-template-columns: 1fr;
  }
  .tier .row {
    flex-wrap: wrap;
  }
  .tier label {
    min-width: 110px;
  }
}
</style>
