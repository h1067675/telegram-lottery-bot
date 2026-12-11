import axios from 'axios';

const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080';

console.log('🚀 ТЕКУЩИЙ API_BASE:', API_BASE);
console.log('🚀 Значение из ENV:', import.meta.env.VITE_API_URL);

const api = axios.create({
  baseURL: API_BASE,
});

api.interceptors.request.use((config) => {
  // @ts-ignore - обращаемся к глобальному объекту Telegram, который внедряет сам Telegram
  const tg = window.Telegram?.WebApp;
  
  if (tg && tg.initData) {
    config.headers['X-Telegram-Init-Data'] = tg.initData;
    console.log('✅ Отправляем реальный X-Telegram-Init-Data');
  } else {
    console.warn('⚠️ Telegram WebApp initData не найден. Проверьте, открыто ли приложение внутри Telegram.');
    
    // Запасной вариант для тестов в обычном браузере (если задан в .env.production)
    const devId = import.meta.env.VITE_DEV_TELEGRAM_ID;
    if (devId) {
      config.headers['X-Dev-Telegram-Id'] = devId;
      console.log('✅ Отправляем запасной X-Dev-Telegram-Id:', devId);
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