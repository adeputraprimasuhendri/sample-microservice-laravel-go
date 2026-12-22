<template>
  <div>
    <h1>Register</h1>

    <form @submit.prevent="onSubmit" style="max-width: 400px;">
      <div style="margin-bottom: 1rem;">
        <label>Name</label><br>
        <input v-model="form.name" type="text" required style="width: 100%; padding: 0.5rem;">
        <p v-if="errors.name" style="color: red; margin: 0.25rem 0 0;">{{ errors.name }}</p>
      </div>

      <div style="margin-bottom: 1rem;">
        <label>Email</label><br>
        <input v-model="form.email" type="email" required style="width: 100%; padding: 0.5rem;">
        <p v-if="errors.email" style="color: red; margin: 0.25rem 0 0;">{{ errors.email }}</p>
      </div>

      <div style="margin-bottom: 1rem;">
        <label>Password</label><br>
        <input v-model="form.password" type="password" required style="width: 100%; padding: 0.5rem;">
        <p v-if="errors.password" style="color: red; margin: 0.25rem 0 0;">{{ errors.password }}</p>
      </div>

      <div style="margin-bottom: 1rem;">
        <label>Confirm Password</label><br>
        <input v-model="form.password_confirmation" type="password" required style="width: 100%; padding: 0.5rem;">
        <p v-if="errors.password_confirmation" style="color: red; margin: 0.25rem 0 0;">{{ errors.password_confirmation }}</p>
      </div>

      <div style="margin-bottom: 1rem;">
        <button type="submit" :disabled="submitting" style="padding: 0.5rem 1.5rem;">
          {{ submitting ? 'Registering...' : 'Register' }}
        </button>
      </div>

      <p>Already have an account? <NuxtLink to="/login">Login</NuxtLink></p>
    </form>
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
