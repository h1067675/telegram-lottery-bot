import axios from 'axios';
import { retrieveLaunchParams } from '@telegram-apps/sdk';

const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080';

const api = axios.create({
  baseURL: API_BASE,
});

// Добавляем Telegram initData в заголовки
api.interceptors.request.use((config) => {
  try {
    const lp = retrieveLaunchParams();
    if (lp.initData) {
      config.headers['X-Telegram-Init-Data'] = lp.initData;
    }
  } catch (e) {
    // В dev-режиме (вне Telegram) используем тестовый заголовок
    const devId = import.meta.env.VITE_DEV_TELEGRAM_ID;
    if (devId) {
      config.headers['X-Dev-Telegram-Id'] = devId;
    }
  }
  return config;
});

export interface Sector {
  id: number;
  position: number;
  prize_name: string;
  is_free_spin: boolean;
}

export interface SpinResponse {
  spin_id: number;
  target_angle: number;
  prize_name: string;
  is_free_spin: boolean;
  spins_left: number;
}

export async function fetchSectors(lotteryId: string): Promise<Sector[]> {
  const res = await api.get<Sector[]>('/api/sectors', {
    params: { lottery_id: lotteryId },
  });
  return res.data;
}

export async function doSpin(lotteryId: string): Promise<SpinResponse> {
  const res = await api.post<SpinResponse>('/api/spin', {
    lottery_id: lotteryId,
  });
  return res.data;
}

export async function confirmSpin(spinId: number, landedSectorId: number): Promise<void> {
  await api.post('/api/spin/confirm', {
    spin_id: spinId,
    landed_sector_id: landedSectorId,
  });
}

export async function fetchSpinsLeft(lotteryId: string): Promise<number> {
  const res = await api.get<{ spins_left: number }>('/api/spins_left', {
    params: { lottery_id: lotteryId },
  });
  return res.data.spins_left;
}