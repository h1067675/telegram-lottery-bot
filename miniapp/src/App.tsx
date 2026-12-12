import { useEffect, useState } from 'react';
import { Wheel } from './components/Wheel';

function App() {
  const [lotteryId, setLotteryId] = useState<string | null>(null);
  const [lotteryName, setLotteryName] = useState<string>(''); // <-- ДОБАВЛЕНО

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const id = params.get('lottery_id');
    const name = params.get('lottery_name') || ''; // <-- ДОБАВЛЕНО
    
    if (id) {
      setLotteryId(id);
      setLotteryName(decodeURIComponent(name)); // <-- ДОБАВЛЕНО: декодируем URL-параметр
    } else {
      const devId = import.meta.env.VITE_DEV_LOTTERY_ID;
      if (devId) setLotteryId(devId);
      
      // <-- ДОБАВЛЕНО: fallback для dev-режима
      const devName = import.meta.env.VITE_DEV_LOTTERY_NAME;
      if (devName) setLotteryName(devName);
    }
  }, []);

  return (
    <div style={{ fontFamily: 'sans-serif', minHeight: '100vh', background: '#f5f5f5' }}>
      {lotteryId ? (
        <Wheel lotteryId={lotteryId} lotteryName={lotteryName} /> // <-- ИЗМЕНЕНО: передаём lotteryName
      ) : (
        <div style={{ textAlign: 'center', padding: 40 }}>
          Загрузка...
        </div>
      )}
    </div>
  );
}

export default App;