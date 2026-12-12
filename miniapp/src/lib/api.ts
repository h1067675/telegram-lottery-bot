import axios from 'axios';

export interface Sector {
  id: number;
  position: number;
  prize_name: string;
  is_free_spin: boolean;
}

export interface SpinResponse {
  spin_id: number;
  sector_id: number;
  prize_name: string;
  is_free_spin: boolean;
  spins_left: number;
  lottery_completed: boolean;
}

const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080';
const api = axios.create({ baseURL: API_BASE });

// Функция для извлечения initData из URL (работает в Telegram Web/Desktop/Mobile)
function getInitDataFromUrl(): string {
  const params = new URLSearchParams(window.location.search);
  
  // Telegram Web передает initData в параметре tgWebAppData
  const tgWebAppData = params.get('tgWebAppData');
  if (tgWebAppData) {
    return tgWebAppData;
  }
  
  // Альтернативный вариант: initData может быть в hash
  const hash = window.location.hash.substring(1);
  const hashParams = new URLSearchParams(hash);
  const initDataFromHash = hashParams.get('tgWebAppData');
  if (initDataFromHash) {
    return initDataFromHash;
  }
  
  return '';
}

api.interceptors.request.use((config) => {
  // 1. Пытаемся получить initData из URL (самый надежный способ для Web)
  let initData = getInitDataFromUrl();
  
  // 2. Если не получилось, пробуем window.Telegram.WebApp (для Desktop/Mobile)
  if (!initData) {
    const tg = (window as any).Telegram?.WebApp;
    if (tg && tg.initData) {
      initData = tg.initData;
    }
  }

  if (initData && initData.length > 0) {
    config.headers['X-Telegram-Init-Data'] = initData;
    console.log('✅ [API] Успех: отправляем initData (длина:', initData.length, ')');
  } else {
    console.error('❌ [API] ОШИБКА: initData не найден ни в URL, ни в window.Telegram');
    console.log('Текущий URL:', window.location.href);
    console.log('Платформа:', (window as any).Telegram?.WebApp?.platform || 'unknown');
  }

  return config;
});

export const fetchSectors = async (lotteryId: string) => {
  const response = await api.get(`/api/sectors?lottery_id=${lotteryId}&_t=${Date.now()}`);
  return response.data;
};

export const doSpin = async (lotteryId: string) => {
  const response = await api.post(`/api/spin`, { lottery_id: lotteryId });
  return response.data;
};

// 🚀 ИСПРАВЛЕНО: Явно указываем snake_case ключи, которые ожидает Go-бэкенд
export const confirmSpin = async (spinId: number, sectorId: number) => {
  const payload = { 
    spin_id: spinId, 
    sector_id: sectorId 
  };
  console.log('🔥 [API] ТОЧНЫЙ PAYLOAD ДЛЯ CONFIRM:', JSON.stringify(payload));
  
  const response = await api.post(`/api/spin/confirm`, payload);
  return response.data;
};