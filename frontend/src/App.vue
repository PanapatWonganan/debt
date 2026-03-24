<template>
  <div v-if="!isLoginPage" class="app-container">
    <nav class="sidebar">
      <div class="logo">
        <i class="pi pi-wallet" style="font-size: 2rem"></i>
        <h2>DebtManager</h2>
      </div>
      <ul class="nav-links">
        <li>
          <router-link to="/">
            <i class="pi pi-home"></i> แดชบอร์ด
          </router-link>
        </li>
        <li>
          <router-link to="/debtors">
            <i class="pi pi-users"></i> ลูกหนี้
          </router-link>
        </li>
        <li>
          <router-link to="/branches">
             <i class="pi pi-building"></i> สาขา
          </router-link>
        </li>
      </ul>
    </nav>
    <main class="main-content">
      <header class="top-nav">
        <h3>ระบบจัดการลูกหนี้และติดตามหนี้สิน</h3>
        <button class="logout-btn" @click="logout"><i class="pi pi-sign-out"></i> ออกจากระบบ</button>
      </header>
      <div class="page-content">
        <router-view></router-view>
      </div>
    </main>
  </div>
  <div v-else>
    <router-view></router-view>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from './store/auth'

const route = useRoute()
const authStore = useAuthStore()

const isLoginPage = computed(() => route.name === 'Login')

const logout = () => {
  authStore.logout()
}
</script>

<style scoped>
.top-nav {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.logout-btn {
  background: transparent;
  border: 1px solid #ef4444;
  color: #ef4444;
  padding: 0.5rem 1rem;
  border-radius: 6px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  transition: all 0.2s;
  font-family: inherit;
  font-size: 0.95rem;
  font-weight: 500;
}
.logout-btn:hover {
  background: #fef2f2;
}
</style>
