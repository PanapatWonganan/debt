<template>
  <div class="login-wrapper">
    <div class="login-container">
      <div class="logo-section">
        <i class="pi pi-wallet logo-icon"></i>
        <h2>DebtManager</h2>
        <p>ลงชื่อเข้าใช้ระบบเพื่อดำเนินการต่อ</p>
      </div>

      <div class="login-form">
        <div class="field">
          <label for="username">ชื่อผู้ใช้งาน</label>
          <input id="username" v-model="username" type="text" class="custom-input" placeholder="กรอกชื่อผู้ใช้งาน..." @keyup.enter="handleLogin" />
        </div>
        
        <div class="field">
          <label for="password">รหัสผ่าน</label>
          <input id="password" v-model="password" type="password" class="custom-input" placeholder="กรอกรหัสผ่าน..." @keyup.enter="handleLogin" />
        </div>

        <div v-if="errorMessage" class="error-message">
          <i class="pi pi-exclamation-circle"></i> {{ errorMessage }}
        </div>

        <button :disabled="loading" class="login-button" @click="handleLogin">
          <i v-if="loading" class="pi pi-spin pi-spinner"></i>
          <span v-else>เข้าสู่ระบบ</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useAuthStore } from '../store/auth'

const username = ref('')
const password = ref('')
const errorMessage = ref('')
const loading = ref(false)

const authStore = useAuthStore()

const handleLogin = async () => {
    if (!username.value || !password.value) {
        errorMessage.value = "กรุณากรอกข้อมูลให้ครบถ้วน"
        return
    }

    loading.value = true
    errorMessage.value = ''

    try {
        await authStore.login(username.value, password.value)
    } catch (error) {
        if (error.response && error.response.status === 401) {
            errorMessage.value = "ชื่อผู้ใช้งานหรือรหัสผ่านไม่ถูกต้อง"
        } else {
            errorMessage.value = "เกิดข้อผิดพลาดในการเชื่อมต่อเซิร์ฟเวอร์"
        }
    } finally {
        loading.value = false
    }
}
</script>

<style scoped>
.login-wrapper {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
  width: 100vw;
  background: linear-gradient(135deg, #1e293b 0%, #0f172a 100%);
}

.login-container {
  background: rgba(255, 255, 255, 0.05);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  border: 1px solid rgba(255, 255, 255, 0.1);
  padding: 3rem 4rem;
  border-radius: 24px;
  width: 100%;
  max-width: 450px;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.5);
}

.logo-section {
  text-align: center;
  margin-bottom: 2.5rem;
  color: white;
}

.logo-icon {
  font-size: 3rem;
  color: #3b82f6;
  margin-bottom: 1rem;
}

.logo-section h2 {
  font-size: 1.8rem;
  font-weight: 700;
  margin: 0 0 0.5rem 0;
}

.logo-section p {
  color: #94a3b8;
  font-size: 0.95rem;
  margin: 0;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.field label {
  color: #cbd5e1;
  font-size: 0.9rem;
  font-weight: 500;
}

.custom-input {
  background: rgba(15, 23, 42, 0.5);
  border: 1px solid rgba(59, 130, 246, 0.3);
  color: white;
  padding: 0.8rem 1rem;
  border-radius: 8px;
  font-size: 1rem;
  outline: none;
  transition: all 0.3s ease;
}

.custom-input:focus {
  border-color: #3b82f6;
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.2);
}

.error-message {
  color: #ef4444;
  font-size: 0.9rem;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  background: rgba(239, 68, 68, 0.1);
  padding: 0.75rem;
  border-radius: 8px;
}

.login-button {
  background: linear-gradient(to right, #3b82f6, #2563eb);
  color: white;
  border: none;
  padding: 1rem;
  border-radius: 8px;
  font-size: 1rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
  display: flex;
  justify-content: center;
  align-items: center;
  margin-top: 0.5rem;
}

.login-button:hover:not(:disabled) {
  opacity: 0.9;
  transform: translateY(-2px);
  box-shadow: 0 10px 15px -3px rgba(59, 130, 246, 0.4);
}

.login-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
