<template>
  <div class="dashboard">
    <div class="header-section">
      <h2>ภาพรวมระบบ (Dashboard Overview)</h2>
      <p>สรุปข้อมูลลูกหนี้และรายการที่ต้องติดตามประจำวันนี้</p>
    </div>

    <div class="stats-grid">
      <Card class="stat-card">
        <template #content>
          <div class="stat-content-wrapper">
            <div class="stat-icon" style="background: #e0e7ff; color: #4f46e5;">
              <i class="pi pi-users"></i>
            </div>
            <div class="stat-info">
              <span class="label">ลูกหนี้ทั้งหมด</span>
              <span class="value">{{ stats.total_debtors }} <small>คน</small></span>
            </div>
          </div>
        </template>
      </Card>
      
      <Card class="stat-card">
        <template #content>
          <div class="stat-content-wrapper">
            <div class="stat-icon" style="background: #fce7f3; color: #db2777;">
              <i class="pi pi-money-bill"></i>
            </div>
            <div class="stat-info">
              <span class="label">ยอดหนี้ค้างรวม</span>
              <span class="value">฿{{ formatCurrency(stats.total_outstanding) }}</span>
            </div>
          </div>
        </template>
      </Card>

      <Card class="stat-card">
        <template #content>
          <div class="stat-content-wrapper">
            <div class="stat-icon" style="background: #fef3c7; color: #d97706;">
              <i class="pi pi-bell"></i>
            </div>
            <div class="stat-info">
              <span class="label">เคสที่ต้องตามวันนี้</span>
              <span class="value" style="color: #d97706">{{ stats.cases_to_follow_today }} <small>รายการ</small></span>
            </div>
          </div>
        </template>
      </Card>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import axios from 'axios';
import Card from 'primevue/card';

const stats = ref({
  total_debtors: 0,
  total_outstanding: 0,
  cases_to_follow_today: 0
});

const fetchStats = async () => {
  try {
    const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
    const response = await axios.get(`${apiUrl}/api/dashboard/stats`);
    stats.value = response.data;
  } catch (error) {
    console.error("Error fetching stats", error);
  }
};

const formatCurrency = (value) => {
    return value.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
};

onMounted(() => {
  fetchStats();
});
</script>

<style scoped>
.header-section {
  margin-bottom: 2.5rem;
}
.header-section h2 { margin: 0 0 0.5rem 0; color: #0f172a; font-size: 1.875rem; font-weight: 700; }
.header-section p { margin: 0; color: #64748b; font-size: 1.1rem; }

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 2rem;
}

.stat-content-wrapper {
  display: flex !important;
  align-items: center !important;
  gap: 1.5rem;
}

.stat-icon {
  width: 72px;
  height: 72px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 2rem;
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
}

.stat-info {
  display: flex;
  flex-direction: column;
}

.stat-info .label {
  font-size: 0.875rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: #64748b;
  font-weight: 600;
  margin-bottom: 0.35rem;
}

.stat-info .value {
  font-size: 2rem;
  font-weight: 700;
  color: #0f172a;
  line-height: 1;
}

.stat-info .value small {
  font-size: 1.125rem;
  color: #64748b;
  font-weight: 500;
}
</style>
