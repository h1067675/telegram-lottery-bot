import { useEffect, useMemo, useState } from 'react';
import { fetchSectors, doSpin, confirmSpin, type Sector, type SpinResponse } from '../lib/api';

interface WheelProps {
  lotteryId: string;
  lotteryName?: string;
}

const COLORS = ['#FF6B6B', '#4ECDC4', '#FFE66D', '#95E1D3', '#F38181', '#AA96DA', '#A8E6CF', '#FFD3B6', '#FFAAA5', '#FF8B94', '#B5EAD7', '#C7CEEA'];

function shuffleArray<T>(array: T[]): T[] {
  const shuffled = [...array];
  for (let i = shuffled.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [shuffled[i], shuffled[j]] = [shuffled[j], shuffled[i]];
  }
  return shuffled;
}

export function Wheel({ lotteryId, lotteryName }: WheelProps) {
  const [shuffledSectors, setShuffledSectors] = useState<Sector[]>([]);
  const [rotation, setRotation] = useState(0);
  const [spinning, setSpinning] = useState(false);
  const [result, setResult] = useState<SpinResponse | null>(null);
  const [spinsLeft, setSpinsLeft] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchSectors(lotteryId)
      .then((data) => {
        setShuffledSectors(shuffleArray(data));
      })
      .catch(() => setError('Не удалось загрузить сектора'));
  }, [lotteryId]);

  const size = 320;
  const radius = size / 2;
  const sectorAngle = shuffledSectors.length ? 360 / shuffledSectors.length : 0;

  const sectorPaths = useMemo(() => {
    return shuffledSectors.map((sector, i) => {
      const startAngle = (i * sectorAngle - 90) * (Math.PI / 180);
      const endAngle = ((i + 1) * sectorAngle - 90) * (Math.PI / 180);
      const x1 = radius + radius * Math.cos(startAngle);
      const y1 = radius + radius * Math.sin(startAngle);
      const x2 = radius + radius * Math.cos(endAngle);
      const y2 = radius + radius * Math.sin(endAngle);
      const largeArc = sectorAngle > 180 ? 1 : 0;
      const path = `M ${radius} ${radius} L ${x1} ${y1} A ${radius} ${radius} 0 ${largeArc} 1 ${x2} ${y2} Z`;

      const textAngle = i * sectorAngle + sectorAngle / 2;
      const textLen = sector.prize_name.length;
      const fontSize = textLen > 14 ? 10 : textLen > 9 ? 12 : 14;

      return { path, sector, textAngle, fontSize };
    });
  }, [shuffledSectors, sectorAngle, radius]);

  const handleSpin = async () => {
    if (spinning) return;
    setError(null);
    setResult(null);
    setSpinning(true);

    try {
      const spinResp = await doSpin(lotteryId);
      
      // Гарантируем вращение только вперед, сохраняя нужный остаток от деления на 360
      let target = spinResp.target_angle;
      while (target <= rotation) {
        target += 360;
      }
      setRotation(target);

      setTimeout(async () => {
        try {
          const landedId = findLandedSectorId(target, shuffledSectors, sectorAngle);
          console.log('🎯 Frontend calculated landed sector ID:', landedId);
          
          await confirmSpin(spinResp.spin_id, landedId);
          setResult(spinResp);
          setSpinsLeft(spinResp.spins_left);
        } catch (e) {
          console.error('Confirm spin error:', e);
          setError('Ошибка подтверждения результата');
        }
        setSpinning(false);
      }, 4100);
    } catch (e: any) {
      setError(e.response?.data || 'Ошибка вращения');
      setSpinning(false);
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', padding: '20px' }}>
      {lotteryName && (
        <h2 style={{ 
          fontSize: 22, fontWeight: 'bold', marginBottom: 16, marginTop: 0,
          textAlign: 'center', color: '#333', maxWidth: 320, wordBreak: 'break-word'
        }}>
          🎡 {lotteryName}
        </h2>
      )}

      <div style={{ position: 'relative', width: size, height: size }}>
        <div style={{
          position: 'absolute', top: -10, left: '50%', transform: 'translateX(-50%)',
          width: 0, height: 0, borderLeft: '15px solid transparent', borderRight: '15px solid transparent',
          borderTop: '25px solid #333', zIndex: 10, filter: 'drop-shadow(0px 2px 2px rgba(0,0,0,0.3))'
        }} />

        <svg
          width={size}
          height={size}
          style={{
            transform: `rotate(${rotation}deg)`,
            transition: spinning ? 'transform 4s cubic-bezier(0.17, 0.67, 0.12, 0.99)' : 'none',
          }}
        >
          {sectorPaths.map((item, i) => {
            // 🎨 ИДЕАЛЬНОЕ ЗАЧЕРКИВАНИЕ:
            // 1. item.sector.is_free_spin — если этот слот уже был выигран в предыдущих спинах
            // 2. result && item.sector.id === result.sector_id — если мы выиграли его ПРЯМО СЕЙЧАС
            const isWon = item.sector.is_free_spin || (result && item.sector.id === result.sector_id);
            
            return (
              <g key={i}>
                <path d={item.path} fill={COLORS[i % COLORS.length]} stroke="#fff" strokeWidth="2" />
                <g transform={`translate(${radius}, ${radius}) rotate(${item.textAngle}) translate(0, -${radius * 0.5}) rotate(-90)`}>
                  <text
                    textAnchor="middle"
                    dominantBaseline="middle"
                    fontSize={item.fontSize}
                    fontWeight="bold"
                    fill={isWon ? '#888' : '#333'} // Серый цвет для выигранных
                    style={{ 
                      textShadow: '0px 1px 2px rgba(255,255,255,0.8)',
                      textDecoration: isWon ? 'line-through' : 'none' // <-- Зачеркивает ОРИГИНАЛЬНОЕ название!
                    }}
                  >
                    {item.sector.prize_name.length > 16 
                      ? item.sector.prize_name.slice(0, 15) + '…' 
                      : item.sector.prize_name}
                  </text>
                </g>
              </g>
            );
          })}
        </svg>
      </div>

      <button
        onClick={handleSpin}
        disabled={spinning || spinsLeft === 0}
        style={{
          marginTop: 24, padding: '14px 40px', fontSize: 18, fontWeight: 'bold', borderRadius: 12, border: 'none',
          background: spinning || spinsLeft === 0 ? '#ccc' : 'linear-gradient(135deg, #4ECDC4 0%, #45B7AA 100%)',
          color: '#fff', cursor: spinning || spinsLeft === 0 ? 'not-allowed' : 'pointer',
          boxShadow: spinning || spinsLeft === 0 ? 'none' : '0px 4px 12px rgba(78, 205, 196, 0.4)', transition: 'all 0.2s ease'
        }}
      >
        {spinning ? 'Крутится...' : spinsLeft === 0 ? 'Попытки закончились' : '🎡 Крутить колесо'}
      </button>

      {spinsLeft !== null && (
        <div style={{ marginTop: 12, fontSize: 15, color: '#555', fontWeight: 500 }}>
          Осталось попыток: <strong>{spinsLeft}</strong>
        </div>
      )}

      {result && (
        <div style={{
          marginTop: 20, padding: 16, borderRadius: 12, textAlign: 'center', maxWidth: 300,
          background: result.is_free_spin ? '#FFF3CD' : '#D4EDDA',
          border: result.is_free_spin ? '1px solid #FFEEBA' : '1px solid #C3E6CB',
        }}>
          <div style={{ fontSize: 16, fontWeight: 'bold', color: result.is_free_spin ? '#856404' : '#155724' }}>
            {result.is_free_spin ? '🔄 Крути ещё раз!' : `🎁 Вы выиграли: ${result.prize_name}`}
          </div>
        </div>
      )}

      {error && (
        <div style={{ marginTop: 10, color: '#dc3545', fontSize: 14, textAlign: 'center', background: '#f8d7da', padding: '8px 16px', borderRadius: 8 }}>
          {error}
        </div>
      )}
    </div>
  );
}

// 🚀 АБСОЛЮТНО ТОЧНАЯ МАТЕМАТИКА (зеркальная логике бэкенда)
function findLandedSectorId(totalRotation: number, shuffledSectors: Sector[], sectorAngle: number): number {
  if (!shuffledSectors || shuffledSectors.length === 0) {
    console.warn('shuffledSectors is empty!');
    return 0;
  }
  
  // 1. Нормализуем угол вращения (остаток от деления на 360)
  const normalizedRotation = ((totalRotation % 360) + 360) % 360;
  
  // 2. Угол, который должен быть в центре сектора, чтобы он оказался наверху (под стрелкой).
  // Это точная обратная формула из backend: baseAngle = 360 - centerOfSector
  const targetCenterAngle = (360 - normalizedRotation) % 360;
  
  let bestSector = shuffledSectors[0];
  let minDiff = 360;
  
  console.log(`🔍 Calculating for rotation: ${totalRotation}, normalized: ${normalizedRotation}, targetCenter: ${targetCenterAngle}`);

  // 3. Ищем сектор, чей центр (рассчитанный по его ПОЗИЦИИ, как это делает бэкенд) 
  // ближе всего к целевому углу. Это автоматически компенсирует jitter бэкенда.
  for (const sector of shuffledSectors) {
    const sectorCenter = ((sector.position - 1) * sectorAngle + sectorAngle / 2) % 360;
    
    let diff = Math.abs(targetCenterAngle - sectorCenter);
    if (diff > 180) diff = 360 - diff; // Учитываем переход через 0/360
    
    console.log(`  Sector pos: ${sector.position}, id: ${sector.id}, center: ${sectorCenter}, diff: ${diff}`);
    
    if (diff < minDiff) {
      minDiff = diff;
      bestSector = sector;
    }
  }
  
  console.log(`✅ Best match: sector ID ${bestSector.id} with diff ${minDiff}`);
  return bestSector.id;
}