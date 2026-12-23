<template>
  <div class="flex min-h-screen bg-white dark:bg-gray-900">
    <div class="flex flex-1 flex-col justify-center px-4 py-12 sm:px-6 lg:flex-none lg:px-20 xl:px-24">
      <div class="mx-auto w-full max-w-sm lg:w-96">
        <h1 class="text-2xl/9 font-bold tracking-tight text-gray-900 dark:text-white">Sign in to your account</h1>
        <p class="mt-2 text-sm/6 text-gray-500 dark:text-gray-400">
          Don't have an account?
          <NuxtLink to="/register" class="font-semibold text-indigo-600 hover:text-indigo-500 dark:text-indigo-400 dark:hover:text-indigo-300">Register</NuxtLink>
        </p>

        <form class="mt-10 space-y-6" @submit.prevent="onSubmit">
          <div>
            <label for="email" class="block text-sm/6 font-medium text-gray-900 dark:text-gray-100">Email address</label>
            <input
                id="email"
                v-model="form.email"
                type="email"
                required
                autocomplete="email"
                :aria-invalid="!!errors.email"
                :aria-describedby="errors.email ? 'email-error' : undefined"
                :class="[inputClass, errors.email ? errorOutline : normalOutline]"
            >
            <p v-if="errors.email" id="email-error" class="mt-2 text-sm text-red-600 dark:text-red-400">{{ errors.email }}</p>
          </div>

          <div>
            <label for="password" class="block text-sm/6 font-medium text-gray-900 dark:text-gray-100">Password</label>
            <input
                id="password"
                v-model="form.password"
                type="password"
                required
                autocomplete="current-password"
                :aria-invalid="!!errors.password"
                :aria-describedby="errors.password ? 'password-error' : undefined"
                :class="[inputClass, errors.password ? errorOutline : normalOutline]"
            >
            <p v-if="errors.password" id="password-error" class="mt-2 text-sm text-red-600 dark:text-red-400">{{ errors.password }}</p>
          </div>

          <button
              type="submit"
              :disabled="submitting"
              class="flex w-full justify-center rounded-md bg-indigo-600 px-3 py-1.5 text-sm/6 font-semibold text-white shadow-xs hover:bg-indigo-500 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600 disabled:cursor-not-allowed disabled:opacity-60 dark:bg-indigo-500 dark:shadow-none dark:hover:bg-indigo-400 dark:focus-visible:outline-indigo-500"
          >
            {{ submitting ? 'Logging in...' : 'Login' }}
          </button>
        </form>
      </div>
    </div>

    <div class="relative hidden w-0 flex-1 lg:block">
      <img
          src="https://images.unsplash.com/photo-1496917756835-20cb06e75b4e?auto=format&fit=crop&w=1908&q=80"
          alt=""
          class="absolute inset-0 size-full object-cover"
      >
    </div>
  </div>
</template>

<script setup lang="ts">
const router = useRouter()
const { login } = useAuth()
const { setAuth } = useAuthState()

const form = reactive({
  email: '',
  password: '',
})

const errors = reactive<Record<string, string>>({})
const submitting = ref(false)

// Styling only
const inputClass = 'mt-2 block w-full rounded-md bg-white px-3 py-1.5 text-base text-gray-900 outline-1 -outline-offset-1 focus:outline-2 focus:-outline-offset-2 sm:text-sm/6 dark:bg-white/5 dark:text-white'
const normalOutline = 'outline-gray-300 focus:outline-indigo-600 dark:outline-white/10 dark:focus:outline-indigo-500'
const errorOutline = 'outline-red-500 focus:outline-red-600'

async function onSubmit() {
  submitting.value = true
  Object.keys(errors).forEach((k) => delete errors[k])

  try {
    const res = await login(form)
    setAuth(res.token, res.user)
    router.push('/profile')
  } catch (e: any) {
    if (e.data?.errors) {
      for (const [field, msgs] of Object.entries(e.data.errors)) {
        errors[field] = Array.isArray(msgs) ? msgs[0] : (msgs as string)
      }
    } else {
      alert(e.data?.message || e.message || 'Login failed')
    }
  } finally {
    submitting.value = false
  }
}
</script>