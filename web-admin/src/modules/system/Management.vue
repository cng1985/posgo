<script setup>
import PaymentSettings from "../payment/Settings.vue";
import { pic } from "../../../../shared/catalog";
import Promotions from "../promotion/Promotions.vue";
import { ref, computed, watch } from "vue";
import {
  ElSwitch,
  ElPagination,
  ElRadioGroup,
  ElRadioButton,
} from "element-plus";
import {
  Plus,
  X,
  Download,
  Package,
  Wallet,
  TrendingUp,
  Undo2,
  ReceiptText,
} from "lucide-vue-next";
import {
  state as s,
  api,
  send,
  notify,
  busy,
  page,
  date,
  money as yuan,
  cents,
} from "../../../../shared/store";
const auditFilter = ref("");
const logs = computed(() =>
  s.value.Logs.filter((l) =>
    [l.RequestID, l.Staff, l.Action, l.Detail, l.Target]
      .join(" ")
      .includes(auditFilter.value.trim()),
  ),
);
const days = ref(7),
  q = ref(""),
  low = ref(false),
  panel = ref(""),
  f = ref({});
const products = ref([]),
  total = ref(0),
  currentPage = ref(1),
  size = ref(20),
  loading = ref(false),
  failure = ref(""),
  retry = ref(0);
watch([q, low, size], () => (currentPage.value = 1));
watch(
  [s, page, currentPage, q, low, size, retry],
  (_, prev, cleanup) => {
    if (page.value !== "商品管理") return;
    const ctrl = new AbortController();
    loading.value = true;
    failure.value = "";
    const timer = setTimeout(async () => {
      try {
        const items = await api(
          "products/search",
          {
            page: currentPage.value,
            size: size.value,
            keyword: q.value,
            low: low.value,
          },
          { signal: ctrl.signal, paged: true },
        );
        if (ctrl.signal.aborted) return;
        total.value = items.total;
        products.value = items.data.map((item) => ({
          ID: item.id,
          Name: item.name,
          Spec: item.spec,
          Category: item.category,
          Code: item.code,
          Hidden: item.hidden,
          Stock: Number(item.stock),
          Price: cents(item.price),
          Pic: item.pic,
        }));
      } catch (e) {
        if (!ctrl.signal.aborted) {
          failure.value = e.message;
          products.value = [];
        }
      } finally {
        if (!ctrl.signal.aborted) loading.value = false;
      }
    }, 120);
    cleanup(() => {
      clearTimeout(timer);
      ctrl.abort();
    });
  },
  { immediate: true },
);
const stats = computed(() => {
  const rows = [];
  for (let i = days.value - 1; i >= 0; i--) {
    const day = new Date();
    day.setDate(day.getDate() - i);
    day.setHours(0, 0, 0, 0);
    const same = (d) => new Date(d).toDateString() === day.toDateString();
    const sales = s.value.Orders.filter((o) => same(o.At)),
      refunds = s.value.Orders.filter((o) => o.Refund && same(o.Refund));
    const gross = sales.reduce((n, o) => n + o.Total, 0),
      refund = refunds.reduce((n, o) => n + o.Total, 0);
    rows.push({
      day: day.toLocaleDateString("zh-CN"),
      count: sales.length,
      gross,
      refund,
      net: gross - refund,
    });
  }
  return rows.reverse();
});
const sum = (k) => stats.value.reduce((n, a) => n + a[k], 0);
const peak = computed(() => Math.max(1, ...stats.value.map((a) => a.gross)));
function edit(title, data) {
  panel.value = title;
  f.value = { ...data };
}
function save() {
  if (panel.value === "库存流水") return;
  let a = f.value,
    op = "product";
  if (panel.value === "新增员工") op = "user";
  else if (panel.value === "调整库存") op = "stock";
  else {
    const { ID, Name, Spec, Category, Code, Hidden, Stock, Pic } = a;
    a = {
      Product: {
        ID,
        Name,
        Spec,
        Category,
        Code,
        Hidden,
        Stock,
        Pic,
        Price: cents(a.yuan),
      },
    };
  }
  send(op, a, () => {
    panel.value = "";
    notify("已保存");
  });
}
const rows = ref([]);
async function history(p) {
  try {
    rows.value = await api("history", { ID: p.ID });
    edit("库存流水", p);
  } catch (e) {
    notify(e.message);
  }
}
async function exportCSV() {
  const range = days.value;
  try {
    await api("reports/export", { Days: range });
  } catch (e) {
    notify(e.message);
    return;
  }
  if (page.value !== "销售报表" || days.value !== range) return;

  const text = [
    "日期,订单数,销售额,退款额,净收款",
    ...stats.value.map((a) =>
      [a.day, a.count, a.gross / 100, a.refund / 100, a.net / 100].join(","),
    ),
  ].join("\r\n");
  const link = document.createElement("a");
  link.href = URL.createObjectURL(
    new Blob(["\ufeff" + text], { type: "text/csv" }),
  );
  link.download = "销售报表.csv";
  link.click();
  URL.revokeObjectURL(link.href);
}
</script>
<template>
  <PaymentSettings v-if="page === '支付配置'" />
  <Promotions v-else-if="page === '促销管理'" />
  <main v-else class="listing panel">
    <div class="row">
      <h2>{{ page }}</h2>
      <input
        v-if="page === '操作日志'"
        v-model="auditFilter"
        placeholder="请求 ID、员工、操作或对象"
      />
      <div class="grow"></div>
      <template v-if="page === '销售报表'"
        ><el-radio-group v-model="days"
          ><el-radio-button v-for="n in [1, 7, 30]" :value="n">{{
            n === 1 ? "今日" : "近" + n + "天"
          }}</el-radio-button></el-radio-group
        ><button @click="exportCSV"><Download />导出</button></template
      >
      <template v-if="page === '商品管理'"
        ><input placeholder="商品、分类或条码" v-model="q" /><el-switch
          v-model="low"
          active-text="库存 ≤ 10"
        /><button
          class="primary"
          @click="edit('新增 SKU', { Pic: 0, Stock: 0, Hidden: false })"
        >
          <Plus />新增 SKU
        </button></template
      >
      <button
        v-if="page === '员工管理'"
        class="primary"
        @click="edit('新增员工', { Admin: false })"
      >
        <Plus />新增员工
      </button>
    </div>
    <div class="scroll">
      <template v-if="page === '销售报表'">
        <div class="metrics">
          <div
            v-for="(key, label) in {
              净收款: 'net',
              销售额: 'gross',
              退款额: 'refund',
              订单数: 'count',
            }"
          >
            <small
              ><component
                :is="
                  {
                    net: Wallet,
                    gross: TrendingUp,
                    refund: Undo2,
                    count: ReceiptText,
                  }[key]
                "
                :size="17"
              />{{ label }}</small
            >
            <h2>{{ key === "count" ? sum(key) : yuan(sum(key)) }}</h2>
          </div>
        </div>
        <h3>每日销售额</h3>
        <div class="chart">
          <div
            v-for="a in [...stats].reverse()"
            :title="a.day + ' ' + yuan(a.gross)"
            :style="{ height: Math.max(1, (a.gross / peak) * 100) + '%' }"
          ></div>
          <span v-if="!sum('gross')">所选时段暂无销售</span>
        </div>
        <table>
          <thead>
            <tr>
              <th>日期</th>
              <th>订单数</th>
              <th>销售额</th>
              <th>退款额</th>
              <th>净收款</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="a in stats">
              <td>{{ a.day }}</td>
              <td>{{ a.count }}</td>
              <td>{{ yuan(a.gross) }}</td>
              <td>{{ yuan(a.refund) }}</td>
              <td>{{ yuan(a.net) }}</td>
            </tr>
          </tbody>
        </table>
      </template>
      <template v-if="page === '商品管理'">
        <p class="empty" v-if="loading">商品加载中…</p>
        <div class="row" v-else-if="failure">
          {{ failure }}<button @click="retry++">重试</button>
        </div>
        <table v-else>
          <thead>
            <tr>
              <th>商品名称</th>
              <th>规格</th>
              <th>SKU 条码</th>
              <th>分类</th>
              <th>单价</th>
              <th>库存</th>
              <th>状态</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in products" :key="p.ID">
              <td>
                <div class="sku-name">
                  <span class="pic" :style="pic(p.Pic)"
                    ><Package v-if="!p.Pic" /></span
                  >{{ p.Name }}
                </div>
              </td>
              <td>{{ p.Spec }}</td>
              <td>{{ p.Code }}</td>
              <td>{{ p.Category }}</td>
              <td>{{ yuan(p.Price) }}</td>
              <td :class="{ warn: p.Stock <= 10 }">{{ p.Stock }}</td>
              <td>
                <span class="order-state" :class="{ refunded: p.Hidden }">{{
                  p.Hidden ? "下架" : "在售"
                }}</span>
              </td>
              <td>
                <div class="row">
                  <button
                    @click="edit('编辑 SKU', { ...p, yuan: p.Price / 100 })"
                  >
                    编辑</button
                  ><button
                    @click="
                      edit('新增规格', {
                        Name: p.Name,
                        Pic: p.Pic,
                        Category: p.Category,
                        Stock: 0,
                        Hidden: false,
                      })
                    "
                  >
                    加规格</button
                  ><button
                    @click="
                      edit('调整库存', {
                        ID: p.ID,
                        Name: p.Name,
                        Spec: p.Spec,
                        Stock: p.Stock,
                      })
                    "
                  >
                    调库存</button
                  ><button @click="history(p)">流水</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <p class="empty" v-if="!loading && !failure && !products.length">
          暂无匹配的 SKU
        </p>
        <el-pagination
          v-if="!loading && !failure && total > 0"
          v-model:current-page="currentPage"
          v-model:page-size="size"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next"
      /></template>
      <table v-if="page === '员工管理'">
        <thead>
          <tr>
            <th>账号</th>
            <th>角色</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in s.Users">
            <td>{{ u.Name }}</td>
            <td>{{ u.Admin ? "管理员" : "收银员" }}</td>
            <td>{{ u.Disabled ? "停用" : "正常" }}</td>
            <td>
              <button
                v-if="u.ID !== s.Me.ID"
                @click="send('toggle', { ID: u.ID })"
              >
                {{ u.Disabled ? "启用" : "停用" }}</button><span v-else
                >当前账号</span
              >
            </td>
          </tr>
        </tbody>
      </table>
      <table v-if="page === '操作日志'">
        <thead>
          <tr>
            <th>时间</th>
            <th>员工</th>
            <th>操作</th>
            <th>结果</th>
            <th>详情（最近 500 条）</th>
            <th>请求 ID</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in logs" :key="a.ID">
            <td>{{ date(a.At) }}</td>
            <td>{{ a.Staff }}</td>
            <td>{{ a.Action }}</td>
            <td>
              {{
                {
                  success: "成功",
                  denied: "拒绝",
                  rollback: "回滚",
                  unknown: "待核对",
                }[a.Result] || "历史记录"
              }}
            </td>
            <td>{{ a.Detail || a.Reason }}</td>
            <td>{{ a.RequestID || "—" }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="panel" class="overlay" @click.self="panel = ''">
      <form class="dialog panel" @submit.prevent="save">
        <div class="row">
          <h2>{{ panel }}</h2>
          <button type="button" @click="panel = ''"><X /></button>
        </div>
        <template v-if="panel === '库存流水'">
          <h3>{{ f.Name }} · {{ f.Spec }}</h3>
          <p>当前库存 {{ f.Stock }} · 最近 500 条</p>
          <p v-if="!rows.length">暂无变动</p>
          <div class="line" v-for="r in rows">
            <div class="row">
              <b>{{ r.Reason }}</b><span
                >{{ r.Delta > 0 ? "+" : "" }}{{ r.Delta }} →
                {{ r.Balance }}</span
              >
            </div>
            <small>{{ date(r.At) }} · {{ r.Staff }} · {{ r.Code }}</small>
          </div> </template
        ><template v-else-if="panel === '新增员工'"
          ><label>登录名<input v-model.trim="f.Name" required /></label
          ><label
            >密码<input
              type="password"
              minlength="8"
              v-model="f.Password"
              required /></label
          ><el-switch v-model="f.Admin" active-text="授予管理员权限"
        /></template>
        <template v-else-if="panel === '调整库存'"
          ><p>{{ f.Name }} · {{ f.Spec }} · 现有 {{ f.Stock }}</p>
          <label
            >增减数量（负数出库）<input
              v-model="f.Delta"
              type="number"
              required /></label
          ><label>变动原因<input v-model.trim="f.Note" required /></label
        ></template>
        <template v-else>
          <label
            >商品名（同名合并为多规格）<input v-model.trim="f.Name" required
          /></label>
          <div class="row">
            <label>规格<input v-model.trim="f.Spec" required /></label
            ><label
              >分类<input v-model.trim="f.Category" required list="categories"
            /></label>
          </div>
          <datalist id="categories">
            <option v-for="c in new Set(s.Products.map((p) => p.Category))">
              {{ c }}
            </option>
          </datalist>
          <label>SKU 条码<input v-model.trim="f.Code" required /></label>
          <div class="row">
            <label
              >售价（元）<input
                v-model="f.yuan"
                type="number"
                step=".01"
                min=".01"
                required /></label
            ><label v-if="!f.ID"
              >初始库存<input v-model="f.Stock" type="number" min="0" required
            /></label>
          </div>
          <label
            >商品图片<select v-model="f.Pic">
              <option :value="0">默认图标</option>
              <option
                v-for="(
                  name, i
                ) in '苹果 香蕉 牛奶 牛角包 草莓 葡萄 橙子 可乐 吐司 酸奶 矿泉水 薯片 牛油果 鸡蛋 巧克力 橙汁'.split(
                  ' ',
                )"
                :value="i + 1"
              >
                {{ name }}
              </option>
            </select></label
          >
          <el-switch v-model="f.Hidden" active-text="下架"
        /></template>
        <button v-if="panel !== '库存流水'" class="primary" :disabled="busy">
          保存
        </button>
      </form>
    </div>
  </main>
</template>
