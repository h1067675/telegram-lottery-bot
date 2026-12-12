import { useEffect, useState } from 'react';
import { Wheel } from './components/Wheel';

function App() {
  const [lotteryId, setLotteryId] = useState<string | null>(null);
  const [lotteryName, setLotteryName] = useState<string>('');

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const id = params.get('lottery_id');
    const name = params.get('lottery_name') || '';
    
    if (id) {
      setLotteryId(id);
      setLotteryName(decodeURIComponent(name));
    } else {
      const devId = import.meta.env.VITE_DEV_LOTTERY_ID;
      if (devId) setLotteryId(devId);
    }
  }, []);

  return (
    <div style={{ fontFamily: 'sans-serif', minHeight: '100vh', background: '#f5f5f5' }}>
      {lotteryId ? (
        <Wheel lotteryId={lotteryId} lotteryName={lotteryName} />
      ) : (
        <div style={{ textAlign: 'center', padding: 40 }}>Загрузка...</div>
      )}
    </div>
  );
}
export default App;