import { useEffect, useMemo, useState } from 'react';
import { fetchSectors, doSpin, confirmSpin, type Sector, type SpinResponse } from '../lib/api';

interface WheelProps {
  lotteryId: string;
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

// --- Вспомогательные функции для текста ---

// Динамический размер шрифта в зависимости от длины текста
const getFontSize = (text: string) => {
  const len = text.length;
  if (len <= 6) return 16;      // Очень короткие: крупный текст
  if (len <= 12) return 13;     // Короткие: средний текст
  if (len <= 20) return 10;     // Средние: стандартный текст
  return 8;                     // Длинные: мелкий текст, чтобы гарантированно влезть
};

// Безопасная обрезка слишком длинных названий
const truncateText = (text: string, maxLength: number = 20) => {
  return text.length > maxLength ? text.substring(0, maxLength) + '...' : text;
};

export function Wheel({ lotteryId }: WheelProps) {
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
      // 1. Рисуем сектор
      const startAngle = (i * sectorAngle - 90) * (Math.PI / 180);
      const endAngle = ((i + 1) * sectorAngle - 90) * (Math.PI / 180);
      const x1 = radius + radius * Math.cos(startAngle);
      const y1 = radius + radius * Math.sin(startAngle);
      const x2 = radius + radius * Math.cos(endAngle);
      const y2 = radius + radius * Math.sin(endAngle);
      const largeArc = sectorAngle > 180 ? 1 : 0;
      const path = `M ${radius} ${radius} L ${x1} ${y1} A ${radius} ${radius} 0 ${largeArc} 1 ${x2} ${y2} Z`;

      // 2. Рассчитываем позицию и поворот текста
      const textAngleRad = (i * sectorAngle + sectorAngle / 2 - 90) * (Math.PI / 180);
      // 0.55 означает, что текст центрируется на 55% пути от центра к краю. 
      // В сочетании с крупным шрифтом это создает эффект "от центра до края".
      const textRadius = radius * 0.55; 
      const tx = radius + textRadius * Math.cos(textAngleRad);
      const ty = radius + textRadius * Math.sin(textAngleRad);
      const rotationDeg = (textAngleRad * 180) / Math.PI + 90;

      // 3. Применяем динамический размер и обрезку
      const safeText = truncateText(sector.prize_name);
      const fontSize = getFontSize(safeText);

      return { path, sector, tx, ty, rotationDeg, fontSize, safeText };
    });
  }, [shuffledSectors, sectorAngle, radius]);

  const handleSpin = async () => {
    if (spinning) return;
    setError(null);
    setResult(null);
    setSpinning(true);
    console.log('Starting spin for lottery:', lotteryId);

    try {
      const spinResp = await doSpin(lotteryId);
      console.log('Spin response:', spinResp);
      const newRotation = rotation + spinResp.target_angle;
      setRotation(newRotation);

      setTimeout(async () => {
        try {
          await confirmSpin(spinResp.spin_id, findLandedSectorId(newRotation, shuffledSectors, sectorAngle));
          setResult(spinResp);
          setSpinsLeft(spinResp.spins_left);
        } catch (e) {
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
      <div style={{ position: 'relative', width: size, height: size }}>
        {/* Стрелка-указатель */}
        <div style={{
          position: 'absolute',
          top: -10,
          left: '50%',
          transform: 'translateX(-50%)',
          width: 0,
          height: 0,
          borderLeft: '15px solid transparent',
          borderRight: '15px solid transparent',
          borderTop: '25px solid #333',
          zIndex: 10,
          filter: 'drop-shadow(0px 2px 2px rgba(0,0,0,0.3))'
        }} />

        <svg
          width={size}
          height={size}
          style={{
            transform: `rotate(${rotation}deg)`,
            transition: spinning ? 'transform 4s cubic-bezier(0.17, 0.67, 0.12, 0.99)' : 'none',
          }}
        >
          {sectorPaths.map((item, i) => (
            <g key={i}>
              <path d={item.path} fill={COLORS[i % COLORS.length]} stroke="#fff" strokeWidth="2" />
              
              {/* Текст по радиусу с динамическим размером */}
              <text
                x={item.tx}
                y={item.ty}
                textAnchor="middle"
                dominantBaseline="middle"
                transform={`rotate(${item.rotationDeg}, ${item.tx}, ${item.ty})`}
                fontSize={item.fontSize}
                fontWeight="bold"
                fill="#333"
                style={{ 
                  textShadow: '0px 1px 3px rgba(255,255,255,0.9)', // Усиленная тень для читаемости на любых цветах
                  pointerEvents: 'none' 
                }}
              >
                {item.safeText}
              </text>
            </g>
          ))}
        </svg>
      </div>

      <button
        onClick={handleSpin}
        disabled={spinning || spinsLeft === 0}
        style={{
          marginTop: 24,
          padding: '14px 40px',
          fontSize: 18,
          fontWeight: 'bold',
          borderRadius: 12,
          border: 'none',
          background: spinning || spinsLeft === 0 ? '#ccc' : 'linear-gradient(135deg, #4ECDC4 0%, #45B7AA 100%)',
          color: '#fff',
          cursor: spinning || spinsLeft === 0 ? 'not-allowed' : 'pointer',
          boxShadow: spinning || spinsLeft === 0 ? 'none' : '0px 4px 12px rgba(78, 205, 196, 0.4)',
          transition: 'all 0.2s ease'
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
          marginTop: 20,
          padding: 16,
          background: result.is_free_spin ? '#FFF3CD' : '#D4EDDA',
          border: result.is_free_spin ? '1px solid #FFEEBA' : '1px solid #C3E6CB',
          borderRadius: 12,
          textAlign: 'center',
          maxWidth: 300,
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

function findLandedSectorId(totalRotation: number, shuffledSectors: Sector[], sectorAngle: number): number {
  const normalized = ((totalRotation % 360) + 360) % 360;
  const raw = (-sectorAngle / 2 - normalized) / sectorAngle;
  const idx = Math.floor(((raw % shuffledSectors.length) + shuffledSectors.length) % shuffledSectors.length);
  return shuffledSectors[idx].id;
}