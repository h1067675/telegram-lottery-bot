import { useEffect, useState } from 'react';
import { retrieveLaunchParams } from '@telegram-apps/sdk';
import { Wheel } from './components/Wheel';

function App() {
  const [lotteryId, setLotteryId] = useState<string | null>(null);

  useEffect(() => {
    // Получаем lottery_id из URL (Telegram открывает Mini App с параметрами)
    const params = new URLSearchParams(window.location.search);
    const id = params.get('lottery_id');
    if (id) {
      setLotteryId(id);
    } else {
      // В dev-режиме можно захардкодить для теста
      const devId = import.meta.env.VITE_DEV_LOTTERY_ID;
      if (devId) setLotteryId(devId);
    }
  }, []);

  return (
    <div style={{ fontFamily: 'sans-serif', minHeight: '100vh', background: '#f5f5f5' }}>
      <h1 style={{ textAlign: 'center', paddingTop: 20 }}>🎡 Лотерея</h1>
      {lotteryId ? (
        <Wheel lotteryId={lotteryId} />
      ) : (
        <div style={{ textAlign: 'center', padding: 40 }}>
          Загрузка...
        </div>
      )}
    </div>
  );
}

export default App;