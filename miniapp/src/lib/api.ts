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

const api = axios.create({
  baseURL: API_BASE,
});

api.interceptors.request.use((config) => {
  // Пытаемся получить initData из Telegram WebApp SDK
  // @ts-ignore
  const tg = window.Telegram?.WebApp;
  
  if (tg && tg.initData && tg.initData.length > 0) {
    config.headers['X-Telegram-Init-Data'] = tg.initData;
  } else {
    // Запасной вариант для локальной разработки (если задан в .env.development)
    const devId = import.meta.env.VITE_DEV_TELEGRAM_ID;
    if (devId) {
      config.headers['X-Dev-Telegram-Id'] = devId;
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