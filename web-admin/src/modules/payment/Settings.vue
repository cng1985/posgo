<script setup>
import { ref, onMounted, computed } from "vue";
import { ShieldCheck, QrCode, LockKeyhole } from "lucide-vue-next";
import { api, state, notify } from "../../../../shared/store";
const channels = ref([]),
  selected = ref(0),
  ready = ref(false),
  error = ref(""),
  saving = ref(false);
const form = computed(() => channels.value[selected.value]);
const wechat = computed(() => form.value?.Method === "微信");
async function load() {
  error.value = "";
  try {
    const data = await api("payments/settings");
    ready.value = data.Ready;
    channels.value = ["微信", "支付宝"].map(
      (Method) =>
        data.Channels?.find((a) => a.Method === Method) || {
          Method,
          Enabled: false,
          Version: 0,
          NotifyBase: location.protocol === "https:" ? location.origin : "",
        },
    );
  } catch (e) {
    error.value = e.message;
  }
}
onMounted(load);
async function save() {
  saving.value = true;
  error.value = "";
  try {
    await api("payments/save", form.value);
    form.value.PrivateKey = "";
    form.value.APIKey = "";
    await load();
    notify("配置已保存，请用小额订单验证收款");
  } catch (e) {
    error.value = e.message;
  } finally {
    saving.value = false;
  }
}
</script>
<template>
  <main class="listing panel">
    <div class="row">
      <h2>支付配置</h2>
      <ShieldCheck class="green" />
    </div>
    <div class="scroll">
      <div class="channels">
        <button
          v-for="(channel, n) in channels"
          :key="channel.Method"
          @click="
            selected = n;
            error = '';
          "
          :disabled="saving"
          :aria-pressed="selected === n"
        >
          <QrCode />{{ channel.Method }}支付<small>{{
            n === 0 ? "Native / 付款码" : "当面付"
          }}</small>
        </button>
      </div>
      <p v-if="!ready" class="warn">
        {{
          state.Demo
            ? "演示门店禁止配置真实支付，请在正式门店操作。"
            : "请先在服务器配置 POS_PAYMENT_KEY，重启后刷新。"
        }}
      </p>
      <p v-if="error" role="alert" class="warn">{{ error }}</p>
      <form
        v-if="form"
        :key="selected"
        autocomplete="off"
        @submit.prevent="save"
      >
        <fieldset :disabled="saving || !ready">
          <label class="wide enable"
            ><input type="checkbox" v-model="form.Enabled" />启用{{
              form.Method
            }}支付</label
          >
          <label>应用 AppID<input required v-model.trim="form.AppID" /></label>
          <label
            >公网回调根地址<input
              type="url"
              required
              placeholder="https://pos.example.com"
              v-model.trim="form.NotifyBase"
          /></label>
          <small class="wide"
            >通知地址　{{
              form.NotifyBase || "https://pos.example.com"
            }}/api/payments/notify/{{ wechat ? "wechat" : "alipay" }}</small
          >
          <template v-if="wechat">
            <label class="wide"
              >付款码门店编号<input
                maxlength="32"
                v-model.trim="form.StoreID"
                placeholder="默认 0001"
            /></label>
            <label
              >微信支付商户号<input required v-model.trim="form.Merchant"
            /></label>
            <label
              >商户 API 证书序列号<input required v-model.trim="form.Serial"
            /></label>
            <label
              >微信支付公钥 ID<input
                required
                placeholder="PUB_KEY_ID_…"
                v-model.trim="form.PublicID"
            /></label>
            <label
              >APIv3 密钥<input
                type="password"
                autocomplete="new-password"
                minlength="32"
                maxlength="32"
                :required="!form.HasPrivate"
                :placeholder="form.HasPrivate ? '留空保留原密钥' : '32 字节'"
                v-model.trim="form.APIKey"
            /></label>
          </template>
          <label
            >{{ wechat ? "微信支付公钥" : "支付宝公钥"
            }}<textarea
              required
              rows="5"
              spellcheck="false"
              v-model.trim="form.PublicKey"
              :placeholder="
                wechat ? 'BEGIN PUBLIC KEY 格式的 PEM' : '请勿填写应用公钥'
              "
            />
          </label>
          <label
            >{{ wechat ? "商户 API 私钥" : "应用私钥（RSA2）"
            }}<textarea
              rows="5"
              spellcheck="false"
              :required="!form.HasPrivate"
              v-model.trim="form.PrivateKey"
              :placeholder="
                form.HasPrivate
                  ? '已加密保存，留空保留原私钥'
                  : '粘贴 PKCS#8 私钥'
              "
            />
          </label>
          <p class="wide">
            <LockKeyhole :size="15" />
            私钥加密保存，提交后不回显。更换商户时请同步更新所有密钥。
          </p>
          <button class="primary">
            {{ saving ? "保存中…" : "保存支付配置" }}
          </button>
        </fieldset>
      </form>
    </div>
  </main>
</template>
<style scoped>
.scroll {
  padding: 3px;
}
.channels {
  display: flex;
  gap: 12px;
  margin-bottom: 18px;
  flex-wrap: wrap;
}
.channels button {
  padding: 14px;
  border: 1px solid var(--line);
}
.channels [aria-pressed="true"] {
  background: var(--light);
  color: var(--g);
  border-color: var(--g);
}
fieldset {
  max-width: 960px;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  border: 0;
  gap: 16px;
  padding: 16px 0;
  min-width: 0;
}
label {
  display: grid;
  gap: 6px;
  min-width: 0;
}
.listing input,
textarea {
  width: 100%;
}
textarea {
  border: 1px solid var(--line);
  border-radius: 10px;
  padding: 12px;
  resize: vertical;
  font: 13px/1.6 monospace;
  min-width: 0;
}
.wide {
  grid-column: 1/-1;
  overflow-wrap: anywhere;
}
.enable {
  display: flex;
  align-items: center;
}
.enable input {
  width: 18px;
  height: 18px;
  accent-color: var(--g);
}
button.primary {
  justify-self: start;
}
@media (max-width: 680px) {
  fieldset {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
