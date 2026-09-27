<template>
  <UModal
    v-model="loginReg"
    :ui="{
      overlay: {
        base: 'backdrop-blur-sm bg-gray-900/50 dark:bg-gray-950/70',
      },
      container: 'flex items-center justify-center min-h-screen',
      width: 'w-full max-w-xs sm:max-w-xs',
      height: 'h-auto max-h-[85dvh] sm:max-h-[80vh]',
    }"
  >
    <div class="relative bg-white dark:bg-gray-900 rounded-xl shadow-xl w-full max-h-[85dvh] sm:max-h-[80vh] flex flex-col">
      <div class="px-4 py-3 sm:px-5 sm:py-3 border-b border-gray-200 dark:border-gray-700">
        <div class="flex items-center justify-between">
          <h3 class="text-lg text-gray-900 dark:text-white">
            {{ title }}
          </h3>
          <UIcon @click="loginReg = false" name="i-heroicons-x-mark" class="text-gray-400 hover:text-gray-500 p-2 cursor-pointer" />
        </div>
      </div>

      <div class="flex-1 overflow-y-auto">
        <div class="p-4 sm:p-5">
          <UForm
            class="space-y-4"
            size="sm"
            :state="state"
            @keyup.enter="doLoginReg"
          >
            <!-- 登录 -->
            <template v-if="mode === 'login'">
              <UFormGroup
                name="username"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <UInput
                  v-model="state.username"
                  placeholder="请输入用户名"
                  size="md"
                  :ui="{
                    base: 'w-full text-sm',
                    rounded: 'rounded-md',
                    placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                  }"
                  class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                >
                  <template #leading>
                    <UIcon name="i-heroicons-user" class="w-4 h-4 text-gray-400" />
                  </template>
                </UInput>
              </UFormGroup>
              <UFormGroup
                name="password"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <UInput
                  type="password"
                  v-model="state.password"
                  placeholder="请输入密码"
                  size="md"
                  :ui="{
                    base: 'w-full text-sm',
                    rounded: 'rounded-md',
                    placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                  }"
                  class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                >
                  <template #leading>
                    <UIcon name="i-heroicons-lock-closed" class="w-4 h-4 text-gray-400" />
                  </template>
                </UInput>
              </UFormGroup>
              <UFormGroup
                name="captcha"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <div class="flex gap-2">
                  <UInput
                    v-model="state.captcha"
                    placeholder="请输入验证码"
                    size="md"
                    :ui="{
                      base: 'flex-1 text-sm',
                      rounded: 'rounded-md',
                      placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                    }"
                    class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                  >
                    <template #leading>
                      <UIcon name="i-heroicons-shield-check" class="w-4 h-4 text-gray-400" />
                    </template>
                  </UInput>
                  <div
                    @click="generateCaptcha(); state.captcha = ''"
                    class="flex items-center justify-center w-16 h-9 bg-gray-100 dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-md cursor-pointer hover:bg-gray-200 dark:hover:bg-gray-600 transition-colors"
                    :title="'点击刷新验证码'"
                  >
                    <span class="text-sm font-mono font-semibold text-gray-700 dark:text-gray-300 select-none">
                      {{ captchaCode }}
                    </span>
                  </div>
                </div>
              </UFormGroup>
            </template>

            <!-- 注册 -->
            <template v-else-if="mode === 'reg'">
              <UFormGroup
                name="username"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <UInput
                  v-model="state.username"
                  placeholder="请输入用户名"
                  size="md"
                  :ui="{
                    base: 'w-full text-sm',
                    rounded: 'rounded-md',
                    placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                  }"
                  class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                >
                  <template #leading>
                    <UIcon name="i-heroicons-user" class="w-4 h-4 text-gray-400" />
                  </template>
                </UInput>
              </UFormGroup>
              <UFormGroup
                name="email"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <UInput
                  v-model="state.email"
                  placeholder="请输入邮箱"
                  size="md"
                  :ui="{
                    base: 'w-full text-sm',
                    rounded: 'rounded-md',
                    placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                  }"
                  class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                >
                  <template #leading>
                    <UIcon name="i-heroicons-envelope" class="w-4 h-4 text-gray-400" />
                  </template>
                </UInput>
              </UFormGroup>
              <UFormGroup
                name="password"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <UInput
                  type="password"
                  v-model="state.password"
                  placeholder="请输入密码"
                  size="md"
                  :ui="{
                    base: 'w-full text-sm',
                    rounded: 'rounded-md',
                    placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                  }"
                  class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                >
                  <template #leading>
                    <UIcon name="i-heroicons-lock-closed" class="w-4 h-4 text-gray-400" />
                  </template>
                </UInput>
              </UFormGroup>
              <UFormGroup
                name="repeatPassword"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <UInput
                  type="password"
                  v-model="state.repeatPassword"
                  placeholder="请确认密码"
                  size="md"
                  :ui="{
                    base: 'w-full text-sm',
                    rounded: 'rounded-md',
                    placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                  }"
                  class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                >
                  <template #leading>
                    <UIcon name="i-heroicons-lock-closed" class="w-4 h-4 text-gray-400" />
                  </template>
                </UInput>
              </UFormGroup>
              <UFormGroup
                name="code"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <div class="flex gap-2">
                  <UInput
                    v-model="state.code"
                    placeholder="请输入邮箱验证码"
                    size="md"
                    :ui="{
                      base: 'flex-1 text-sm',
                      rounded: 'rounded-md',
                      placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                    }"
                    class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                  >
                    <template #leading>
                      <UIcon name="i-heroicons-shield-check" class="w-4 h-4 text-gray-400" />
                    </template>
                  </UInput>
                  <UButton
                    @click="sendCode"
                    :disabled="countdown > 0 || sendingCode"
                    :loading="sendingCode"
                    size="md"
                    :ui="{
                      base: 'shrink-0 whitespace-nowrap px-3 min-w-[104px] text-sm flex items-center justify-center',
                      rounded: 'rounded-md'
                    }"
                  >
                    {{ countdown > 0 ? `${countdown}s` : "获取验证码" }}
                  </UButton>
                </div>
              </UFormGroup>
            </template>

            <!-- 忘记密码 -->
            <template v-else>
              <UFormGroup
                name="email"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <UInput
                  v-model="state.email"
                  placeholder="请输入注册邮箱"
                  size="md"
                  :ui="{
                    base: 'w-full text-sm',
                    rounded: 'rounded-md',
                    placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                  }"
                  class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                >
                  <template #leading>
                    <UIcon name="i-heroicons-envelope" class="w-4 h-4 text-gray-400" />
                  </template>
                </UInput>
              </UFormGroup>
              <UFormGroup
                name="code"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <div class="flex gap-2">
                  <UInput
                    v-model="state.code"
                    placeholder="请输入邮箱验证码"
                    size="md"
                    :ui="{
                      base: 'flex-1 text-sm',
                      rounded: 'rounded-md',
                      placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                    }"
                    class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                  >
                    <template #leading>
                      <UIcon name="i-heroicons-shield-check" class="w-4 h-4 text-gray-400" />
                    </template>
                  </UInput>
                  <UButton
                    @click="sendCode"
                    :disabled="countdown > 0 || sendingCode"
                    :loading="sendingCode"
                    size="md"
                    :ui="{
                      base: 'shrink-0 whitespace-nowrap px-3 min-w-[104px] text-sm flex items-center justify-center',
                      rounded: 'rounded-md'
                    }"
                  >
                    {{ countdown > 0 ? `${countdown}s` : "获取验证码" }}
                  </UButton>
                </div>
              </UFormGroup>
              <UFormGroup
                name="password"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <UInput
                  type="password"
                  v-model="state.password"
                  placeholder="请输入新密码"
                  size="md"
                  :ui="{
                    base: 'w-full text-sm',
                    rounded: 'rounded-md',
                    placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                  }"
                  class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                >
                  <template #leading>
                    <UIcon name="i-heroicons-lock-closed" class="w-4 h-4 text-gray-400" />
                  </template>
                </UInput>
              </UFormGroup>
              <UFormGroup
                name="repeatPassword"
                :ui="{
                  container: 'space-y-1'
                }"
              >
                <UInput
                  type="password"
                  v-model="state.repeatPassword"
                  placeholder="请确认新密码"
                  size="md"
                  :ui="{
                    base: 'w-full text-sm',
                    rounded: 'rounded-md',
                    placeholder: 'placeholder-gray-400 dark:placeholder-gray-500'
                  }"
                  class="focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                >
                  <template #leading>
                    <UIcon name="i-heroicons-lock-closed" class="w-4 h-4 text-gray-400" />
                  </template>
                </UInput>
              </UFormGroup>
            </template>

            <div class="space-y-4">
              <UButton
                @click="doLoginReg"
                :disabled="pending"
                :loading="pending"
                size="md"
                block
                class="rounded-md font-medium"
                :ui="{
                  base: 'w-full py-2.5 text-sm',
                  rounded: 'rounded-md'
                }"
              >
                {{ submitText }}
              </UButton>

              <div class="flex items-center justify-center gap-4 mt-4">
                <template v-if="mode === 'login'">
                  <UButton
                    color="gray"
                    variant="link"
                    @click="switchMode('reg')"
                    v-if="sysConfig.enableRegister"
                    class="text-xs sm:text-sm font-medium"
                    size="sm"
                  >
                    没有账户？请注册
                  </UButton>
                  <UButton
                    color="gray"
                    variant="link"
                    @click="switchMode('forgot')"
                    class="text-xs sm:text-sm font-medium"
                    size="sm"
                  >
                    忘记密码？
                  </UButton>
                </template>
                <template v-else>
                  <UButton
                    color="gray"
                    variant="link"
                    @click="switchMode('login')"
                    class="text-xs sm:text-sm font-medium"
                    size="sm"
                  >
                    {{ mode === 'reg' ? "已有账户？请登录" : "返回登录" }}
                  </UButton>
                </template>
              </div>
            </div>
          </UForm>
        </div>
      </div>
    </div>
  </UModal>
</template>

<script setup lang="ts">
import type { LoginResp, SysConfigVO, UserVO } from "~/types";
import { useGlobalState } from "~/store";
import { toast } from "vue-sonner";

const sysConfig = useState<SysConfigVO>("sysConfig");
const currentUser = useState<UserVO>("userinfo");
const global = useGlobalState();

type Mode = "login" | "reg" | "forgot";
const mode = ref<Mode>("login");
const loginReg = defineModel<boolean>({ default: false });
const state = reactive({
  username: "",
  password: "",
  repeatPassword: "",
  email: "",
  code: "",
  captcha: "",
});

const pending = ref(false);
const sendingCode = ref(false);
const countdown = ref(0);
let codeTimer: ReturnType<typeof setInterval> | null = null;
const captchaCode = ref("");
const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

const title = computed(() =>
  mode.value === "login" ? "用户登录" : mode.value === "reg" ? "注册账户" : "找回密码",
);
const submitText = computed(() =>
  mode.value === "login" ? "登录" : mode.value === "reg" ? "注册" : "重置密码",
);

const generateCaptcha = () => {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789';
  let result = '';
  for (let i = 0; i < 4; i++) {
    result += chars.charAt(Math.floor(Math.random() * chars.length));
  }
  captchaCode.value = result;
};

const validateCaptcha = () => {
  return state.captcha.toLowerCase() === captchaCode.value.toLowerCase();
};

// 初始生成一次图形验证码（组件常驻挂载，watch(mode) 只在切换模式时触发）
generateCaptcha();

const startCountdown = () => {
  countdown.value = 60;
  codeTimer = setInterval(() => {
    countdown.value--;
    if (countdown.value <= 0 && codeTimer) {
      clearInterval(codeTimer);
      codeTimer = null;
    }
  }, 1000);
};

const sendCode = async () => {
  if (!emailRegex.test(state.email)) {
    toast.warning("请输入正确的邮箱地址");
    return;
  }
  if (!sysConfig.value.enableEmail) {
    toast.warning("管理员未开启邮箱服务");
    return;
  }
  sendingCode.value = true;
  try {
    await useMyFetch(mode.value === "reg" ? "/user/sendRegCode" : "/user/sendResetCode", {
      email: state.email,
    });
    toast.success("验证码已发送，请查收邮件");
    startCountdown();
  } catch (err: any) {
    toast.error(err?.message || "验证码发送失败");
  } finally {
    sendingCode.value = false;
  }
};

onUnmounted(() => {
  if (codeTimer) clearInterval(codeTimer);
});

const switchMode = (target: Mode) => {
  mode.value = target;
};

const doLoginReg = async () => {
  pending.value = true
  try {
    if (mode.value === "login") {
      if (!state.username) {
        toast.warning("用户名为空或不正确")
        return
      }
      if (!state.password) {
        toast.warning("密码为空或不正确")
        return
      }
      if (!validateCaptcha()) {
        toast.warning("验证码为空或不正确")
        generateCaptcha()
        state.captcha = ""
        return
      }

      global.value.userinfo = await useMyFetch<LoginResp>("/user/login", state);
      toast.success("登录成功，正在跳转...");
      loginReg.value = false;
      location.reload();
    } else if (mode.value === "reg") {
      if (state.username.length < 3) {
        toast.warning("用户名最少3个字符");
        return;
      }
      if (!emailRegex.test(state.email)) {
        toast.warning("请输入正确的邮箱地址");
        return;
      }
      if (!state.code) {
        toast.warning("请输入邮箱验证码");
        return;
      }
      if (!state.password) {
        toast.warning("密码为空或不正确");
        return;
      }
      if (state.password !== state.repeatPassword) {
        toast.warning("两次密码输入不一致");
        return;
      }
      await useMyFetch("/user/reg", state);
      toast.success("注册成功，请登录");
      switchMode("login");
      state.password = "";
      state.code = "";
    } else {
      if (!emailRegex.test(state.email)) {
        toast.warning("请输入正确的邮箱地址");
        return;
      }
      if (!state.code) {
        toast.warning("请输入邮箱验证码");
        return;
      }
      if (!state.password) {
        toast.warning("请输入新密码");
        return;
      }
      if (state.password !== state.repeatPassword) {
        toast.warning("两次密码输入不一致");
        return;
      }
      await useMyFetch("/user/resetPassword", state);
      toast.success("密码重置成功，请登录");
      switchMode("login");
      state.password = "";
      state.repeatPassword = "";
      state.code = "";
    }
  } catch (err: any) {
    if (mode.value === "login") {
      generateCaptcha();
      state.captcha = "";
      toast.error(err?.message || "用户不存在或密码不正确");
    } else {
      toast.error(err?.message || "操作失败");
    }
  } finally {
    pending.value = false;
  }
};

watch(mode, () => {
  state.captcha = "";
  generateCaptcha();
});
</script>

<style scoped></style>
