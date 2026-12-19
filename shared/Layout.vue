<script setup>
import { ref, computed, watch } from "vue";
import {
  Store,
  QrCode,
  Tags,
  ShoppingBag,
  Monitor,
  Sprout,
  ReceiptText,
  Users,
  Clock3,
  ChevronDown,
  X,
  ChartNoAxesCombined,
  Package,
  UserCog,
  ClipboardList,
  ArrowLeftRight,
  Search,
  Printer,
  Plus,
  LogOut,
  RefreshCw,
} from "lucide-vue-next";
import {
  admin,
  state as s,
  error,
  modal as m,
  draft as d,
  page,
  busy,
  demo,
  ready,
  money as yuan,
  cents,
  date,
  shift,
  show,
  notify,
  refresh,
  init,
  send,
} from "./store";
import "./style.css";
defineProps(["view"]);
const nav = admin
  ? {
      销售报表: ChartNoAxesCombined,
      商品管理: Package,
      促销管理: Tags,
      支付配置: QrCode,
      订单: ReceiptText,
      会员: Users,
      员工管理: UserCog,
      班次: Clock3,
      操作日志: ClipboardList,
    }
  : { 收银台: Monitor, 订单: ReceiptText, 会员: Users, 交班: Clock3 };
const login = ref({}),
  q = ref(""),
  menu = ref(false),
  status = ref("");
watch(page, () => {
  q.value = "";
  status.value = "";
  menu.value = false;
  refresh().catch((e) => notify(e.message));
});
const members = computed(() =>
  s.value.Members.filter((a) => (a.Name + a.Phone).includes(q.value)),
);
const orders = computed(() =>
  s.value.Orders.filter(
    (a) =>
      (!status.value || status.value === (a.Refund ? "已退款" : "已完成")) &&
      [
        a.ID,
        a.TradeID,
        a.PaymentNo,
        a.Staff,
        a.Method,
        a.Note,
        ...a.Lines.map((l) => l.Name),
      ]
        .join(" ")
        .includes(q.value),
  ),
);
function print() {
  window.print();
}
function history(id) {
  show(
    "订单详情",
    s.value.Orders.find((a) => a.ID === id),
  );
}
init();
</script>
<template>
  <div v-if="error" class="toast">{{ error }}</div>
  <div v-if="!s" class="login">
    <form class="panel" v-if="ready" @submit.prevent="send('login', login)">
      <h2><ShoppingBag /> 拾光{{ admin ? "管理端" : "收银" }}</h2>
      <label
        >账号<input v-model.trim="login.Name" required autocomplete="username"
      /></label>
      <label
        >密码<input
          v-model="login.Password"
          required
          type="password"
          autocomplete="current-password"
      /></label>
      <button class="primary">登录</button>
      <button v-if="demo" type="button" @click="send('demo', { Admin: admin })">
        进入演示
      </button>
      <a :href="admin ? '/' : '/admin/'">{{
        admin ? "返回收银台" : "管理端登录"
      }}</a>
    </form>
  </div>
  <div v-else class="app" :class="{ admin }">
    <header>
      <div class="logo">
        <span><Sprout /></span>拾光{{ admin ? "管理" : "收银" }}
      </div>
      <nav>
        <button
          v-for="(icon, key) in nav"
          :class="{ active: page === key }"
          @click="page = key"
        >
          <component :is="icon" />{{ key }}
        </button>
      </nav>
      <div class="grow"></div>
      <button
        v-if="!admin"
        class="shift-status"
        :class="{ closed: !shift }"
        @click="page = '交班'"
      >
        {{ shift ? "已开班" : "未开班" }}
      </button>
      <span class="store"><Store />拾光便利店</span>
      <button class="account" @click="menu = !menu">
        <b>{{ s.Me.Name.slice(-1) }}</b>{{ s.Me.Name
        }}<ChevronDown :size="15" />
      </button>
      <div class="panel menu" v-if="menu">
        <small
          >{{ s.Demo ? "演示门店 · " : ""
          }}{{ s.Me.Admin ? "管理员" : "收银员" }}</small
        >
        <a :href="admin ? '/' : '/admin/'"
          ><ArrowLeftRight />{{ admin ? "进入收银台" : "进入管理端" }}</a
        >
        <button
          @click="
            refresh()
              .then(() => notify('数据已刷新'))
              .catch((e) => notify(e.message));
            menu = false;
          "
        >
          <RefreshCw />刷新数据
        </button>
        <button @click="send('logout')"><LogOut />退出登录</button>
      </div>
    </header>
    <component
      :is="view"
      v-show="!['订单', '会员', '交班', '班次'].includes(page)"
    />
    <main
      v-if="['订单', '会员', '交班', '班次'].includes(page)"
      class="panel listing"
    >
      <div class="row">
        <h2>{{ page }}记录</h2>
        <div class="grow"></div>
        <select
          v-if="page === '订单'"
          v-model="status"
          aria-label="订单状态"
          class="order-filter"
        >
          <option value="">全部状态</option>
          <option>已完成</option>
          <option>已退款</option>
        </select>
        <input
          v-if="['订单', '会员'].includes(page)"
          v-model="q"
          :placeholder="
            page === '订单' ? '搜索单号、商品、收银员' : '搜索会员姓名、手机号'
          "
        />
        <button
          v-if="page === '会员'"
          class="primary"
          @click="show('新增会员')"
        >
          <Plus />新增会员
        </button>
      </div>
      <div class="scroll">
        <table v-if="page === '订单'">
          <thead>
            <tr>
              <th>订单号</th>
              <th>时间</th>
              <th>收银员</th>
              <th>收款方式</th>
              <th>金额</th>
              <th>状态</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="!orders.length">
              <td class="empty" colspan="7">暂无符合条件的订单</td>
            </tr>
            <tr v-for="o in orders" @click="history(o.ID)">
              <td>#{{ o.ID }}</td>
              <td>{{ date(o.At) }}</td>
              <td>{{ o.Staff }}</td>
              <td>{{ o.Method }}</td>
              <td>{{ yuan(o.Total) }}</td>
              <td>
                <span class="order-state" :class="{ refunded: o.Refund }">{{
                  o.Refund ? "已退款" : "已完成"
                }}</span>
              </td>
              <td><button>查看详情</button></td>
            </tr>
          </tbody>
        </table>
        <table v-else-if="page === '会员'">
          <thead>
            <tr>
              <th>姓名</th>
              <th>手机号</th>
              <th>会员折扣</th>
              <th>积分</th>
              <th>{{ admin ? "累计" : "本人经手" }}消费</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="a in members">
              <td>{{ a.Name }}</td>
              <td>{{ a.Phone }}</td>
              <td>9.5 折</td>
              <td>{{ a.Points }}</td>
              <td>
                {{
                  yuan(
                    s.Orders.filter(
                      (o) => o.MemberID === a.ID && !o.Refund,
                    ).reduce((n, o) => n + o.Total, 0),
                  )
                }}
              </td>
            </tr>
          </tbody>
        </table>
        <template v-else>
          <div class="row shift">
            <strong>{{
              shift ? "当前班次 · " + date(shift.Start) : "尚未开班"
            }}</strong><span v-if="shift"
              >应有现金 {{ yuan(shift.Opening + shift.Cash) }}</span
            >
            <div class="grow"></div>
            <button
              class="primary"
              @click="show(shift ? '交班结算' : '开班', { amount: 0 })"
            >
              {{ shift ? "交班结算" : "开班" }}
            </button>
          </div>
          <table>
            <thead>
              <tr>
                <th>收银员</th>
                <th>开班</th>
                <th>交班</th>
                <th>备用金</th>
                <th>净收</th>
                <th>现金净收</th>
                <th>长短款</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="a in s.Shifts">
                <td>{{ a.Staff }}</td>
                <td>{{ date(a.Start) }}</td>
                <td>{{ a.End ? date(a.End) : "当班中" }}</td>
                <td>{{ yuan(a.Opening) }}</td>
                <td>{{ yuan(a.Net) }}</td>
                <td>{{ yuan(a.Cash) }}</td>
                <td>{{ a.End ? yuan(a.Actual - a.Opening - a.Cash) : "—" }}</td>
              </tr>
            </tbody>
          </table>
        </template>
        <p
          class="empty"
          v-if="
            (page === '订单' && !orders.length) ||
            (page === '会员' && !members.length)
          "
        >
          暂无记录
        </p>
      </div>
    </main>
    <div class="overlay" v-if="m" @click.self="m = ''">
      <div class="dialog panel" role="dialog">
        <div class="row">
          <h2>{{ m }}</h2>
          <button aria-label="关闭" @click="m = ''"><X /></button>
        </div>
        <form
          v-if="m === '新增会员'"
          @submit.prevent="send('member', d, d.attach)"
        >
          <label>姓名<input v-model.trim="d.Name" required /></label
          ><label
            >手机号<input
              v-model.trim="d.Phone"
              pattern="1[0-9]{10}"
              required /></label
          ><button class="primary">保存</button>
        </form>
        <form
          v-if="['开班', '交班结算'].includes(m)"
          @submit.prevent="
            shift
              ? send('close', {
                  ID: shift.ID,
                  Actual: cents(d.amount),
                  Total: shift.Cash + shift.Opening,
                })
              : send('open', { Opening: cents(d.amount) })
          "
        >
          <label
            >{{ shift ? "实点现金" : "备用金" }}（元）<input
              type="number"
              min="0"
              step=".01"
              v-model="d.amount"
              required
          /></label>
          <p v-if="shift">
            应有 {{ yuan(shift.Cash + shift.Opening) }} · 差额
            {{ yuan(cents(d.amount) - shift.Cash - shift.Opening) }}
          </p>
          <button class="primary">确认{{ m }}</button>
        </form>
        <template v-if="['订单详情', '收款成功'].includes(m)">
          <section id="receipt">
            <h3>拾光便利店 · #{{ d.ID }}</h3>
            <p>
              {{ date(d.At) }} · {{ d.Staff }}
              {{ d.MemberID ? " · 会员 #" + d.MemberID : "" }}
            </p>
            <p v-if="d.TradeID" style="overflow-wrap: anywhere">
              商户单号 {{ d.PaymentNo }}<br />渠道流水 {{ d.TradeID }}
            </p>
            <div class="row line" v-for="l in d.Lines">
              <span
                >{{ l.Name }} {{ l.Spec }}<br /><small
                  >{{ yuan(l.Price) }} × {{ l.Qty }}</small
                ></span
              ><b>{{ yuan(l.Price * l.Qty) }}</b>
            </div>
            <p>
              优惠合计
              {{
                yuan(d.Lines.reduce((n, l) => n + l.Price * l.Qty, 0) - d.Total)
              }}
              {{ d.Note }}
            </p>
            <template v-if="d.Benefit">
              <div v-for="h in d.Benefit.Hits" class="row">
                <span>{{ h.Name }}</span><b>−{{ yuan(h.Saving) }}</b>
              </div>
              <div v-if="d.Benefit.MemberSaving">
                会员优惠 {{ yuan(d.Benefit.MemberSaving) }}
              </div>
              <div v-if="d.Benefit.Credit">
                现金券抵扣 {{ yuan(d.Benefit.Credit) }}
              </div>
              <div v-if="d.Benefit.Points">
                {{ d.Refund ? "已撤销" : "赠送" }} {{ d.Benefit.Points }} 积分
              </div>
              <div v-if="d.Benefit.Issued">
                赠券 {{ yuan(d.Benefit.Issued) }} ·
                {{ d.Refund ? "已作废" : d.Benefit.IssuedCode }}
              </div>
              <p v-if="d.Benefit.NoRefund" class="warn">促销订单不可退款</p>
            </template>
            <h3>{{ d.Method }} · {{ yuan(d.Total) }}</h3>
            <p>实收 {{ yuan(d.Paid) }}　找零 {{ yuan(d.Paid - d.Total) }}</p>
            <p v-if="d.Refund">
              已退款 · {{ d.By }} · {{ date(d.Refund) }} · {{ d.Reason }}
            </p>
          </section>
          <div class="row">
            <button
              v-if="!d.Refund && !d.Benefit?.NoRefund"
              @click="
                shift
                  ? show('整单退款', { ID: d.ID, Total: d.Total })
                  : notify('请先开班')
              "
            >
              退款</button
            ><button class="primary" @click="print"><Printer />打印小票</button>
          </div>
        </template>
        <form
          v-if="m === '整单退款'"
          @submit.prevent="send('refund', d, history)"
        >
          <p>请在原渠道退回 {{ yuan(d.Total) }} 后确认。库存将自动恢复。</p>
          <label>退款原因<input v-model.trim="d.Note" required /></label
          ><button class="primary">已退款，确认入账</button>
        </form>
      </div>
    </div>
  </div>
</template>
