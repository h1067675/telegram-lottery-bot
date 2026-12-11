import axios from 'axios';

// 1. Экспортируем типы, которые ожидает Wheel.tsx
export interface Sector {
  id: number;              // <-- ДОБАВЛЕНО: ID сектора из базы данных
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
  // 🚨 ЯДЕРНЫЙ ВАРИАНТ: Жестко прошиваем ваш ID, чтобы обойти все проблемы кэша и SDK
  const forcedId = '51867202'; 
  
  config.headers['X-Dev-Telegram-Id'] = forcedId;
  
  console.log('💥 [ЯДЕРНЫЙ ТЕСТ] Отправляем жестко заданный X-Dev-Telegram-Id:', forcedId);
  console.log('💥 [ЯДЕРНЫЙ ТЕСТ] API_BASE:', API_BASE);

  return config;
});

export const fetchSectors = async (lotteryId: string) => {
  // Добавляем случайный параметр, чтобы сломать кэш браузера на уровне запроса
  const cacheBuster = new Date().getTime();
  const response = await api.get(`/api/sectors?lottery_id=${lotteryId}&_t=${cacheBuster}`);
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