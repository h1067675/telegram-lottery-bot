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

api.interceptors.request.use((config) => {
  // Приводим window к any, чтобы TypeScript не ругался на отсутствие свойства Telegram
  const tg = (window as any).Telegram?.WebApp;

  if (tg && tg.initData && tg.initData.length > 0) {
    config.headers['X-Telegram-Init-Data'] = tg.initData;
    console.log('✅ [API] Успех: отправляем реальный X-Telegram-Init-Data');
  } else {
    console.error('❌ [API] КРИТИЧЕСКАЯ ОШИБКА: initData отсутствует!');
    console.error('1. Убедитесь, что приложение открыто ВНУТРИ Telegram (Desktop или Mobile).');
    console.error('2. В обычном браузере (Chrome/Safari) это работать не будет.');
    
    // То же самое приведение типа здесь
    console.log('Отладка window:', (window as any).Telegram);
    
    // Принудительно прерываем запрос, чтобы не спамить бэкенд невалидными запросами
    throw new Error('Telegram WebApp initData not found. Please open this app inside Telegram.');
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

export const confirmSpin = async (spinId: number, sectorId: number) => {
  const response = await api.post(`/api/spin/confirm`, { spin_id: spinId, sector_id: sectorId });
  return response.data;
};