import axios from 'axios';

const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080';
const DEV_ID = import.meta.env.VITE_DEV_TELEGRAM_ID;

console.log('🚀 [API] API_BASE:', API_BASE);
console.log('🚀 [API] DEV_ID:', DEV_ID);

const api = axios.create({
  baseURL: API_BASE,
});

api.interceptors.request.use((config) => {
  // @ts-ignore
  const tg = window.Telegram?.WebApp;
  
  console.log('🔍 [API] Telegram WebApp object exists:', !!tg);
  console.log('🔍 [API] tg.initData:', tg ? tg.initData : 'tg is undefined');

  if (tg && tg.initData && tg.initData.length > 0) {
    config.headers['X-Telegram-Init-Data'] = tg.initData;
    console.log('✅ [API] SUCCESS: Added X-Telegram-Init-Data');
  } else {
    console.warn('⚠️ [API] FAILED: No initData found in window.Telegram.WebApp');
    
    if (DEV_ID) {
      config.headers['X-Dev-Telegram-Id'] = DEV_ID;
      console.log('🛠 [API] FALLBACK: Added X-Dev-Telegram-Id:', DEV_ID);
    } else {
      console.error('❌ [API] CRITICAL: No DEV_ID provided in .env.production either!');
    }
  }

  return config;
});

export const fetchSectors = async (lotteryId: string) => {
  const response = await api.get(`/api/sectors?lottery_id=${lotteryId}`);
  return response.data;
};

export const doSpin = async (lotteryId: string) => {
  const response = await api.post(`/api/spin`, { lottery_id: lotteryId });
  return response.data;
};

export const confirmSpin = async (spinId: number, sectorId: number) => {
  const response = await api.post(`/api/spin/confirm`, { spin_id: spinId, sector_id: sectorId });
  return response.data;
};