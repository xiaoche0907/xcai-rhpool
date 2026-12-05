<script setup>
import { computed, onUnmounted, ref, watch } from 'vue'
import { Button, Input, ModalShell } from 'nanocat-ui'
import { api } from '@/api'

const props = defineProps({
  open: { type: Boolean, default: false },
})
const emit = defineEmits(['close', 'created'])

const mode = ref('sms') // sms | wechat
const sessionId = ref('')
const status = ref('')
const step = ref('')
const message = ref('')
const email = ref('')
const qr = ref('')
const qrLoading = ref(false)
const phone = ref('')
const code = ref('')
const countdown = ref(0)
const busy = ref(false)
const error = ref('')
let timer = 0
let ticker = 0

const running = computed(() => status.value === 'waiting')
const succeeded = computed(() => status.value === 'success')
const failed = computed(() => ['failed', 'timeout', 'cancelled'].includes(status.value))
const canSend = computed(() => running.value && countdown.value === 0 && /^\d{6,15}$/.test(phone.value.trim()))
const canVerify = computed(() => running.value && code.value.trim().length >= 4)

const statusLabel = computed(() => {
  switch (status.value) {
    case 'waiting':
      return '进行中'
    case 'success':
      return '登录成功'
    case 'failed':
      return '失败'
    case 'cancelled':
      return '已取消'
    case 'timeout':
      return '超时'
    default:
      return '未开始'
  }
})

const tone = computed(() => {
  if (succeeded.value) return 'text-[hsl(var(--tone-success-strong))]'
  if (failed.value) return 'text-[hsl(var(--tone-error-strong))]'
  return 'text-muted-foreground'
})

function stopPolling() {
  if (timer) {
    clearInterval(timer)
    timer = 0
  }
}

function stopTicker() {
  if (ticker) {
    clearInterval(ticker)
    ticker = 0
  }
}

function startCountdown(sec = 60) {
  stopTicker()
  countdown.value = sec
  ticker = setInterval(() => {
    countdown.value -= 1
    if (countdown.value <= 0) stopTicker()
  }, 1000)
}

function reset() {
  stopPolling()
  stopTicker()
  sessionId.value = ''
  status.value = ''
  step.value = ''
  message.value = ''
  email.value = ''
  qr.value = ''
  code.value = ''
  countdown.value = 0
  error.value = ''
}

async function poll() {
  if (!sessionId.value) return
  try {
    const res = await api.getBrowserLogin(sessionId.value)
    status.value = res.status
    step.value = res.step || ''
    message.value = res.message || ''
    email.value = res.email || res?.account?.email || ''
    if (res.qr_base64) qr.value = res.qr_base64
    if (res.status === 'success') {
      stopPolling()
      stopTicker()
      emit('created', res.account || null)
    } else if (['failed', 'cancelled', 'timeout'].includes(res.status)) {
      stopPolling()
    }
  } catch (e) {
    status.value = 'failed'
    message.value = e.message || '查询登录状态失败'
    stopPolling()
  }
}

async function loadQR() {
  if (!sessionId.value) return
  qrLoading.value = true
  try {
    const res = await api.getBrowserQR(sessionId.value)
    qr.value = res.qr_base64 || ''
  } catch (e) {
    error.value = e.message || '获取二维码失败'
  } finally {
    qrLoading.value = false
  }
}

async function refreshQR() {
  if (!sessionId.value) return
  qrLoading.value = true
  error.value = ''
  try {
    const res = await api.refreshBrowserQR(sessionId.value)
    qr.value = res.qr_base64 || ''
  } catch (e) {
    error.value = e.message || '刷新二维码失败'
  } finally {
    qrLoading.value = false
  }
}

async function start(nextMode) {
  reset()
  mode.value = nextMode
  status.value = 'waiting'
  message.value = nextMode === 'sms' ? '正在打开登录页…' : '正在获取二维码…'
  try {
    const res = await api.startBrowserLogin(nextMode)
    sessionId.value = res.id
    timer = setInterval(poll, 2000)
    if (nextMode === 'wechat') {
      // 二维码渲染比页面加载慢，轮几次再取
      for (let i = 0; i < 8 && !qr.value; i += 1) {
        if (i) await new Promise((r) => setTimeout(r, 1500))
        await loadQR()
      }
    }
  } catch (e) {
    status.value = 'failed'
    message.value = e.message || '打开登录页失败'
  }
}

async function switchMode(next) {
  if (next === mode.value) return
  await start(next)
}

async function sendSMS() {
  if (!canSend.value) return
  busy.value = true
  error.value = ''
  try {
    const res = await api.sendBrowserSMS(sessionId.value, phone.value.trim())
    status.value = res.status
    message.value = res.message || '验证码已发送'
    startCountdown(60)
  } catch (e) {
    error.value = e.message || String(e)
  } finally {
    busy.value = false
  }
}

async function verifySMS() {
  if (!canVerify.value) return
  busy.value = true
  error.value = ''
  try {
    const res = await api.verifyBrowserSMS(sessionId.value, code.value.trim())
    status.value = res.status
    step.value = res.step || ''
    message.value = res.message || '已提交，等待登录结果'
  } catch (e) {
    error.value = e.message || String(e)
  } finally {
    busy.value = false
  }
}

async function cancel() {
  if (sessionId.value) {
    try {
      await api.cancelBrowserLogin(sessionId.value)
    } catch {
      /* 取消失败不阻塞前端 */
    }
  }
  stopPolling()
  status.value = 'cancelled'
  message.value = '已取消'
}

watch(
  () => props.open,
  (v) => {
    if (v) {
      start(mode.value)
      return
    }
    // 关弹窗就把后台浏览器收掉，避免留下占用
    if (running.value && sessionId.value) {
      api.cancelBrowserLogin(sessionId.value).catch(() => {})
    }
    reset()
  },
)

onUnmounted(() => {
  stopPolling()
  stopTicker()
})
</script>

<template>
  <ModalShell
    :open="open"
    title="登录 RunningHub 账号"
    description="全程在控制台完成：手机号收验证码登录，或直接扫微信二维码。登录成功后自动带 token 和指纹入库。"
    size-class="max-w-xl"
    close-on-overlay
    @close="emit('close')"
  >
    <div class="space-y-4">
      <div class="flex gap-2">
        <button
          type="button"
          class="rounded-xl border px-3 py-1.5 text-sm transition"
          :class="mode === 'sms' ? 'border-primary bg-primary/10 font-medium' : 'border-border text-muted-foreground'"
          @click="switchMode('sms')"
        >
          手机号验证码
        </button>
        <button
          type="button"
          class="rounded-xl border px-3 py-1.5 text-sm transition"
          :class="mode === 'wechat' ? 'border-primary bg-primary/10 font-medium' : 'border-border text-muted-foreground'"
          @click="switchMode('wechat')"
        >
          微信扫码
        </button>
      </div>

      <div v-if="mode === 'sms'" class="space-y-3">
        <label class="block space-y-1.5">
          <span class="text-xs font-medium text-muted-foreground">手机号</span>
          <div class="flex gap-2">
            <Input v-model="phone" type="tel" block placeholder="RunningHub 绑定/注册的手机号" class="flex-1" />
            <Button size="sm" :disabled="!canSend || busy" @click="sendSMS">
              {{ countdown > 0 ? `${countdown}s` : '发送验证码' }}
            </Button>
          </div>
        </label>
        <label class="block space-y-1.5">
          <span class="text-xs font-medium text-muted-foreground">验证码</span>
          <div class="flex gap-2">
            <Input v-model="code" type="text" block placeholder="手机收到的 6 位验证码" class="flex-1" />
            <Button size="sm" :disabled="!canVerify || busy" @click="verifySMS">登录</Button>
          </div>
        </label>
      </div>

      <div v-else class="space-y-2">
        <div class="flex items-center justify-center rounded-xl border border-border bg-white p-3">
          <img v-if="qr" :src="`data:image/png;base64,${qr}`" alt="微信登录二维码" class="h-44 w-44" />
          <p v-else class="py-14 text-xs text-muted-foreground">
            {{ qrLoading ? '二维码加载中…' : '二维码未就绪' }}
          </p>
        </div>
        <div class="flex items-center justify-between text-xs text-muted-foreground">
          <span>用微信扫一扫，在手机上确认登录</span>
          <Button size="sm" variant="outline" :disabled="qrLoading || !running" @click="refreshQR">刷新二维码</Button>
        </div>
      </div>

      <div class="rounded-xl border border-border bg-muted/40 px-4 py-3 text-sm">
        <p class="font-medium">状态：<span :class="tone">{{ statusLabel }}</span></p>
        <p v-if="message" class="mt-1 text-xs text-muted-foreground">{{ message }}</p>
        <p v-if="email" class="mt-1 text-xs">账号：{{ email }}</p>
        <p v-if="error" class="mt-1 text-xs text-[hsl(var(--tone-error-strong))]">{{ error }}</p>
      </div>

      <div class="flex items-center justify-end gap-2">
        <Button v-if="running" size="sm" variant="outline" @click="cancel">取消</Button>
        <Button v-if="failed" size="sm" variant="outline" @click="start(mode)">重试</Button>
        <Button size="sm" @click="emit('close')">关闭</Button>
      </div>
    </div>
  </ModalShell>
</template>