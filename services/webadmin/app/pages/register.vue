<template>
  <div class="flex min-h-screen bg-white dark:bg-gray-900">
    <div class="flex flex-1 flex-col justify-center px-4 py-12 sm:px-6 lg:flex-none lg:px-20 xl:px-24">
      <div class="mx-auto w-full max-w-sm lg:w-96">
        <h1 class="text-2xl/9 font-bold tracking-tight text-gray-900 dark:text-white">Create your account</h1>
        <p class="mt-2 text-sm/6 text-gray-500 dark:text-gray-400">
          Already have an account?
          <NuxtLink to="/login" class="font-semibold text-indigo-600 hover:text-indigo-500 dark:text-indigo-400 dark:hover:text-indigo-300">Login</NuxtLink>
        </p>

        <form class="mt-10 space-y-6" @submit.prevent="onSubmit">
          <div v-for="field in fields" :key="field.key">
            <label :for="field.key" class="block text-sm/6 font-medium text-gray-900 dark:text-gray-100">{{ field.label }}</label>
            <input
                :id="field.key"
                v-model="form[field.key]"
                :type="field.type"
                :autocomplete="field.autocomplete"
                required
                :aria-invalid="!!errors[field.key]"
                :aria-describedby="errors[field.key] ? `${field.key}-error` : undefined"
                :class="[inputClass, errors[field.key] ? errorOutline : normalOutline]"
            >
            <p v-if="errors[field.key]" :id="`${field.key}-error`" class="mt-2 text-sm text-red-600 dark:text-red-400">{{ errors[field.key] }}</p>
          </div>

          <button
              type="submit"
              :disabled="submitting"
              class="flex w-full justify-center rounded-md bg-indigo-600 px-3 py-1.5 text-sm/6 font-semibold text-white shadow-xs hover:bg-indigo-500 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600 disabled:cursor-not-allowed disabled:opacity-60 dark:bg-indigo-500 dark:shadow-none dark:hover:bg-indigo-400 dark:focus-visible:outline-indigo-500"
          >
            {{ submitting ? 'Registering...' : 'Register' }}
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
const { register } = useAuth()
const { setAuth } = useAuthState()

const form = reactive({
  name: '',
  email: '',
  password: '',
  password_confirmation: '',
})

const errors = reactive<Record<string, string>>({})
const submitting = ref(false)

// UI only
const fields: { key: keyof typeof form, label: string, type: string, autocomplete: string }[] = [
  { key: 'name', label: 'Name', type: 'text', autocomplete: 'name' },
  { key: 'email', label: 'Email address', type: 'email', autocomplete: 'email' },
  { key: 'password', label: 'Password', type: 'password', autocomplete: 'new-password' },
  { key: 'password_confirmation', label: 'Confirm password', type: 'password', autocomplete: 'new-password' },
]
const inputClass = 'mt-2 block w-full rounded-md bg-white px-3 py-1.5 text-base text-gray-900 outline-1 -outline-offset-1 focus:outline-2 focus:-outline-offset-2 sm:text-sm/6 dark:bg-white/5 dark:text-white'
const normalOutline = 'outline-gray-300 focus:outline-indigo-600 dark:outline-white/10 dark:focus:outline-indigo-500'
const errorOutline = 'outline-red-500 focus:outline-red-600'

async function onSubmit() {
  submitting.value = true
  Object.keys(errors).forEach((k) => delete errors[k])

  try {
    const res = await register(form)
    setAuth(res.token, res.user)
    router.push('/profile')
  } catch (e: any) {
    if (e.data?.errors) {
      for (const [field, msgs] of Object.entries(e.data.errors)) {
        errors[field] = Array.isArray(msgs) ? msgs[0] : (msgs as string)
      }
    } else {
      alert(e.data?.message || e.message || 'Registration failed')
    }
  } finally {
    submitting.value = false
  }
}
</script>