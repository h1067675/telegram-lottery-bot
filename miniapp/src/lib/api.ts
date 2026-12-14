import axios, { AxiosError } from 'axios';

export interface Sector {
  id: number;
  position: number;
  prize_name: string;
  is_free_spin: boolean;
  won_at: string | null;
}

export interface SpinResponse {
  spin_id: number;
  sector_id: number; 
  target_angle: number;
  prize_name: string;
  is_free_spin: boolean;
  already_won: boolean;
  spins_left: number;
  limit_reached?: boolean;
}

export interface SectorsResponse {
  sectors: Sector[];
  spins_left: number;
  max_wins_per_day: number;
  active_fulfillments: number;
  can_spin: boolean;
}

const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080';
const api = axios.create({ baseURL: API_BASE });

function getInitDataFromUrl(): string {
  const params = new URLSearchParams(window.location.search);
  const tgWebAppData = params.get('tgWebAppData');
  if (tgWebAppData) {
    return tgWebAppData;
  }
  
  const hash = window.location.hash.substring(1);
  const hashParams = new URLSearchParams(hash);
  const initDataFromHash = hashParams.get('tgWebAppData');
  if (initDataFromHash) {
    return initDataFromHash;
  }
  
  return '';
}

api.interceptors.request.use((config) => {
  let initData = getInitDataFromUrl();
  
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
  }

  return config;
});

export const fetchSectors = async (lotteryId: string): Promise<SectorsResponse> => {
  const response = await api.get(`/api/sectors?lottery_id=${lotteryId}&_t=${Date.now()}`);
  return response.data;
};

export const doSpin = async (lotteryId: string) => {
  const response = await api.post(`/api/spin`, { lottery_id: lotteryId });
  return response.data;
};

export const confirmSpin = async (spinId: number, sectorId: number) => {
  const payload = {
    spin_id: spinId,
    sector_id: sectorId
  };
  console.log('🔥 [API] Отправляем confirm с payload:', JSON.stringify(payload));
  const response = await api.post(`/api/spin/confirm`, payload);
  return response.data;
};