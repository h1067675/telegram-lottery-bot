import { useEffect, useMemo, useState } from 'react';
import { fetchSectors, doSpin, confirmSpin, type Sector, type SpinResponse } from '../lib/api';

interface WheelProps {
  lotteryId: string;
  lotteryName?: string;
}

const COLORS = ['#FF6B6B', '#4ECDC4', '#FFE66D', '#95E1D3', '#F38181', '#AA96DA', '#A8E6CF', '#FFD3B6', '#FFAAA5', '#FF8B94', '#B5EAD7', '#C7CEEA'];

// 🚀 УБРАНО: shuffleArray больше не нужен, бэкенд уже перемешивает сектора

export function Wheel({ lotteryId, lotteryName }: WheelProps) {
  const [sectors, setSectors] = useState<Sector[]>([]); // 🚀 ИЗМЕНЕНО: sectors вместо shuffledSectors
  const [rotation, setRotation] = useState(0);
  const [spinning, setSpinning] = useState(false);
  const [result, setResult] = useState<SpinResponse | null>(null);
  const [spinsLeft, setSpinsLeft] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchSectors(lotteryId)
      .then((data) => {
        setSectors(data); // 🚀 ИЗМЕНЕНО: просто сохраняем данные без перемешивания
      })
      .catch(() => setError('Не удалось загрузить сектора'));
  }, [lotteryId]);

  const size = 320;
  const radius = size / 2;
  const sectorAngle = sectors.length ? 360 / sectors.length : 0;

  const sectorPaths = useMemo(() => {
    return sectors.map((sector, i) => {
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
  }, [sectors, sectorAngle, radius]);

  const handleSpin = async () => {
    if (spinning) return;
    setError(null);
    setResult(null);
    setSpinning(true);

    // 🚀 ШАГ 1: Сразу начинаем крутить колесо (10 оборотов за 4 секунды)
    const initialRotation = rotation + 3600;
    setRotation(initialRotation);

    try {
      // 🚀 ШАГ 2: Параллельно отправляем запрос на бэкенд
      const spinResp: SpinResponse = await doSpin(lotteryId);
      console.log('🎯 Получен ответ от бэкенда:', spinResp);

      // 🚀 ШАГ 3: Вычисляем точный угол для остановки на нужном секторе
      const targetSector = sectors.find(s => s.id === spinResp.sector_id);
      if (!targetSector) {
        throw new Error('Target sector not found');
      }

      const sectorCenterAngle = (targetSector.position - 1) * sectorAngle + sectorAngle / 2;
      const targetStopAngle = 360 - sectorCenterAngle;

      // Убедимся, что finalRotation больше текущего initialRotation
      let finalRotation = targetStopAngle;
      while (finalRotation < initialRotation) {
        finalRotation += 360;
      }

      // 🚀 ШАГ 4: Устанавливаем финальный угол (колесо плавно остановится)
      setRotation(finalRotation);

      // 🚀 ШАГ 5: Ждем завершения анимации и подтверждаем результат
      setTimeout(async () => {
        try {
          // Используем sector_id из ответа бэкенда (гарантия 100% совпадения!)
          await confirmSpin(spinResp.spin_id, spinResp.sector_id);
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
            transition: 'transform 4s cubic-bezier(0.17, 0.67, 0.12, 0.99)',
          }}
        >
          {sectorPaths.map((item, i) => {
            // 🎯 ЛОГИКА ЗАЧЕРКИВАНИЯ (ВОТ ЗДЕСЬ ПРОБЛЕМА):
            // Если зачеркнуто ВСЁ, значит item.sector.won_at НЕ РАВЕН null
            
            // 👇 ДОБАВИМ ЛОГ, ЧТОБЫ УВИДЕТЬ, ЧТО ИМЕННО ПРИХОДИТ С БЕКЕНДА
            console.log(`Сектор: "${item.sector.prize_name}", won_at:`, item.sector.won_at, `| тип:`, typeof item.sector.won_at);

            // 🛠 ИСПРАВЛЕНИЕ: Используем !! для надежной проверки.
            // Это превратит null, undefined и "" (пустую строку) в false.
            // А реальную дату (например, "2026-12-12T10:00:00Z") в true.
            const isWon = !!item.sector.won_at; 
            
            return (
              <g key={i}>
                <path d={item.path} fill={COLORS[i % COLORS.length]} stroke="#fff" strokeWidth="2" />
                <g transform={`translate(${radius}, ${radius}) rotate(${item.textAngle}) translate(0, -${radius * 0.5}) rotate(-90)`}>
                  <text
                    textAnchor="middle"
                    dominantBaseline="middle"
                    fontSize={item.fontSize}
                    fontWeight="bold"
                    fill={isWon ? '#888' : '#333'} // <-- 1. Меняем цвет на серый
                    style={{
                      textShadow: '0px 1px 2px rgba(255,255,255,0.8)',
                      textDecoration: isWon ? 'line-through' : 'none' // <-- 2. Включаем зачеркивание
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
          background: result.is_free_spin || result.already_won ? '#FFF3CD' : '#D4EDDA',
          border: result.is_free_spin || result.already_won ? '1px solid #FFEEBA' : '1px solid #C3E6CB',
        }}>
          <div style={{ fontSize: 16, fontWeight: 'bold', color: result.is_free_spin || result.already_won ? '#856404' : '#155724' }}>
            {result.already_won
              ? '🔄 Этот сектор уже был выигран! Крути ещё раз!'
              : result.is_free_spin 
                ? '🔄 Крути ещё раз!' 
                : `🎁 Вы выиграли: ${result.prize_name}`
            }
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