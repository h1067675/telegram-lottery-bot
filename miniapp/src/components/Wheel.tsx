import { useEffect, useMemo, useState, useRef } from 'react';
import { fetchSectors, doSpin, confirmSpin, type Sector, type SpinResponse, type SectorsResponse } from '../lib/api';

interface WheelProps {
  lotteryId: string;
  lotteryName?: string;
}

const COLORS = ['#FF6B6B', '#4ECDC4', '#FFE66D', '#95E1D3', '#F38181', '#AA96DA', '#A8E6CF', '#FFD3B6', '#FFAAA5', '#FF8B94', '#B5EAD7', '#C7CEEA'];

// 🎵 Класс для генерации звука щелчка
class ClickSound {
  private ctx: AudioContext | null = null;
  play() {
    if (!this.ctx) this.ctx = new (window.AudioContext || (window as any).webkitAudioContext)();
    if (this.ctx.state === 'suspended') this.ctx.resume();
    const osc = this.ctx.createOscillator();
    const gain = this.ctx.createGain();
    osc.connect(gain);
    gain.connect(this.ctx.destination);
    osc.frequency.value = 200; // Низкий тон для щелчка
    osc.type = 'triangle';
    gain.gain.setValueAtTime(0.3, this.ctx.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.01, this.ctx.currentTime + 0.03);
    osc.start(this.ctx.currentTime);
    osc.stop(this.ctx.currentTime + 0.03);
  }
}

export function Wheel({ lotteryId, lotteryName }: WheelProps) {
  const [sectors, setSectors] = useState<Sector[]>([]);
  const [rotation, setRotation] = useState(0);
  const [spinning, setSpinning] = useState(false);
  const [result, setResult] = useState<SpinResponse | null>(null);
  const [spinsLeft, setSpinsLeft] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [soundEnabled, setSoundEnabled] = useState(true);
  
  // Новые состояния для лимита
  const [maxWinsPerDay, setMaxWinsPerDay] = useState<number>(0);
  const [activeFulfillments, setActiveFulfillments] = useState<number>(0);
  const [canSpin, setCanSpin] = useState<boolean>(true);

  // 🛠 ИСПРАВЛЕНО: добавлены начальные значения для useRef, чтобы удовлетворить TypeScript
  const clickSoundRef = useRef(new ClickSound());
  const lastSectorIndexRef = useRef<number>(-1);
  const animationFrameRef = useRef<number | undefined>(undefined);
  const startRotationRef = useRef<number>(0);
  const targetRotationRef = useRef<number>(0);
  const startTimeRef = useRef<number>(0);

  useEffect(() => {
    fetchSectors(lotteryId)
      .then((data: SectorsResponse) => {
        setSectors(data.sectors);
        setSpinsLeft(data.spins_left);
        setMaxWinsPerDay(data.max_wins_per_day);
        setActiveFulfillments(data.active_fulfillments);
        setCanSpin(data.can_spin);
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
      const fontSize = textLen > 14 ? 10 : textLen > 10 ? 12 : 14;
      return { path, sector, textAngle, fontSize };
    });
  }, [sectors, sectorAngle, radius]);


  const handleSpin = async () => {
    if (spinning || !canSpin) return;
    setError(null);
    setResult(null);
    setSpinning(true);
    lastSectorIndexRef.current = -1;

    try {
      const spinResp: SpinResponse = await doSpin(lotteryId);
      const targetSector = sectors.find(s => s.id === spinResp.sector_id);
      if (!targetSector) throw new Error('Target sector not found');

      const sectorCenterAngle = (targetSector.position - 1) * sectorAngle + sectorAngle / 2;
      const targetStopAngle = 360 - sectorCenterAngle;
      let finalRotation = targetStopAngle;
      
      // Добавляем минимум 5 полных оборотов (1800 градусов) для красоты
      while (finalRotation < rotation + 1800) {
        finalRotation += 360;
      }

      // 🚀 Запускаем JS-анимацию вместо CSS
      startRotationRef.current = rotation;
      targetRotationRef.current = finalRotation;
      startTimeRef.current = Date.now();
      const duration = 4000;

      const animate = () => {
        const elapsed = Date.now() - startTimeRef.current;
        const progress = Math.min(elapsed / duration, 1);
        const easeOut = 1 - Math.pow(1 - progress, 3); // Плавное замедление
        const currentRotation = startRotationRef.current + (targetRotationRef.current - startRotationRef.current) * easeOut;
        
        setRotation(currentRotation);

        // 🎯 Отслеживаем смену сектора для звука и вибрации
        const normalizedRotation = ((currentRotation % 360) + 360) % 360;
        const targetCenterAngle = (360 - normalizedRotation) % 360;
        let currentSectorIndex = -1;
        let minDiff = 360;

        for (let i = 0; i < sectors.length; i++) {
          const s = sectors[i];
          const sCenter = ((s.position - 1) * sectorAngle + sectorAngle / 2) % 360;
          let diff = Math.abs(targetCenterAngle - sCenter);
          if (diff > 180) diff = 360 - diff;
          if (diff < minDiff) {
            minDiff = diff;
            currentSectorIndex = i;
          }
        }

        if (currentSectorIndex !== -1 && currentSectorIndex !== lastSectorIndexRef.current) {
          lastSectorIndexRef.current = currentSectorIndex;
          if (soundEnabled) clickSoundRef.current.play();
          if (navigator.vibrate) navigator.vibrate(25); // Вибрация 25мс
        }

        if (progress < 1) {
          animationFrameRef.current = requestAnimationFrame(animate);
        } else {
          setTimeout(async () => {
            try {
              await confirmSpin(spinResp.spin_id, spinResp.sector_id);
              setResult(spinResp);
              setSpinsLeft(spinResp.spins_left);
              if (navigator.vibrate) navigator.vibrate([50, 50, 50]); // Финальная вибрация
            } catch (e) {
              console.error('Confirm spin error:', e);
              setError('Ошибка подтверждения результата');
            }
            setSpinning(false);
          }, 200);
        }
      };
      animationFrameRef.current = requestAnimationFrame(animate);
    } catch (e: any) {
      if (e.response?.status === 429 && e.response?.data?.limit_reached) {
        setCanSpin(false);
        setError('Лимит активных подарков исчерпан. Крутить можно после исполнения хотя бы одного подарка.');
      } else {
        setError(e.response?.data || 'Ошибка вращения');
      }
      setSpinning(false);
    }
  };

  useEffect(() => {
    return () => { 
      if (animationFrameRef.current) {
        cancelAnimationFrame(animationFrameRef.current); 
      }
    };
  }, []);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', padding: '20px' }}>
      {lotteryName && (
        <h2 style={{ fontSize: 22, fontWeight: 'bold', marginBottom: 16, marginTop: 0, textAlign: 'center', color: '#333', maxWidth: 320, wordBreak: 'break-word' }}>
          🎡 {lotteryName}
        </h2>
      )}

      <div style={{ position: 'relative', width: size, height: size }}>
        <div style={{ position: 'absolute', top: -10, left: '50%', transform: 'translateX(-50%)', width: 0, height: 0, borderLeft: '15px solid transparent', borderRight: '15px solid transparent', borderTop: '25px solid #333', zIndex: 10, filter: 'drop-shadow(0px 2px 2px rgba(0,0,0,0.3))' }} />
        
        <button onClick={() => setSoundEnabled(!soundEnabled)} style={{ position: 'absolute', top: 10, right: 10, padding: '6px 10px', fontSize: 18, background: 'rgba(255,255,255,0.9)', border: 'none', borderRadius: 8, cursor: 'pointer', zIndex: 20 }}>
          {soundEnabled ? '🔊' : '🔇'}
        </button>

        <svg width={size} height={size} style={{ transform: `rotate(${rotation}deg)` }}>
          {sectorPaths.map((item, i) => {
            const isWon = !!item.sector.won_at; 
            
            return (
              <g key={i}>
                <path d={item.path} fill={COLORS[i % COLORS.length]} stroke="#fff" strokeWidth="2" />
                
                {/* 
                  ЛОГИКА ПОЗИЦИОНИРОВАНИЯ:
                  1. translate(${radius}, ${radius}) — переносим начало координат в центр колеса.
                  2. rotate(${item.textAngle}) — поворачиваем ось вдоль середины сектора.
                  3. translate(0, -${radius * 0.2}) — сдвигаем точку начала текста от центра к краю всего на 20% 
                    (это максимально близко к центру, но с небольшим отступом, чтобы текст не налез на самую точку).
                  4. rotate(90) — поворачиваем сам текст так, чтобы он читался от центра к краю.
                */}
                <g transform={`translate(${radius}, ${radius}) rotate(${item.textAngle}) translate(0, -${radius * 0.2}) rotate(270)`}>
                  <text
                    textAnchor="start" // <-- КЛЮЧЕВОЕ ИЗМЕНЕНИЕ: текст начинается в точке трансформации и растет "вперед" (к краю)
                    dominantBaseline="middle"
                    fontSize={item.fontSize}
                    fontWeight="bold"
                    fill={isWon ? '#888' : '#333'}
                    style={{
                      textShadow: '0px 1px 2px rgba(255,255,255,0.8)',
                      textDecoration: isWon ? 'line-through' : 'none'
                    }}
                  >
                    {/* Увеличили лимит обрезки до 18 символов, так как текст теперь использует всё пространство от центра до края */}
                    {item.sector.prize_name.length > 20
                      ? item.sector.prize_name.slice(0, 19) + '…'
                      : item.sector.prize_name}
                  </text>
                </g>
              </g>
            );
          })}
        </svg>
      </div>

      <button onClick={handleSpin} disabled={spinning || spinsLeft === 0 || !canSpin} style={{ marginTop: 24, padding: '14px 40px', fontSize: 18, fontWeight: 'bold', borderRadius: 12, border: 'none', background: spinning || spinsLeft === 0 || !canSpin ? '#ccc' : 'linear-gradient(135deg, #4ECDC4 0%, #45B7AA 100%)', color: '#fff', cursor: spinning || spinsLeft === 0 || !canSpin ? 'not-allowed' : 'pointer', boxShadow: spinning || spinsLeft === 0 || !canSpin ? 'none' : '0px 4px 12px rgba(78, 205, 196, 0.4)', transition: 'all 0.2s ease' }}>
        {spinning ? 'Крутится...' : spinsLeft === 0 ? 'Попытки закончились' : !canSpin ? '🔒 Лимит активных подарков' : '🎡 Крутить колесо'}
      </button>

      {spinsLeft !== null && <div style={{ marginTop: 12, fontSize: 15, color: '#555', fontWeight: 500 }}>Осталось попыток: <strong>{spinsLeft}</strong></div>}
      
      {maxWinsPerDay > 0 && (
        <div style={{ marginTop: 8, fontSize: 14, color: '#666', fontWeight: 500 }}>
          Активных подарков: <strong>{activeFulfillments}</strong> / <strong>{maxWinsPerDay}</strong>
        </div>
      )}

      {result && (
        <div style={{ marginTop: 20, padding: 16, borderRadius: 12, textAlign: 'center', maxWidth: 300, background: result.is_free_spin || result.already_won ? '#FFF3CD' : '#D4EDDA', border: result.is_free_spin || result.already_won ? '1px solid #FFEEBA' : '1px solid #C3E6CB' }}>
          <div style={{ fontSize: 16, fontWeight: 'bold', color: result.is_free_spin || result.already_won ? '#856404' : '#155724' }}>
            {result.already_won ? '🔄 Этот сектор уже был выигран! Крути ещё раз!' : result.is_free_spin ? '🔄 Крути ещё раз!' : `🎁 Вы выиграли: ${result.prize_name}`}
          </div>
        </div>
      )}
      {error && <div style={{ marginTop: 10, color: '#dc3545', fontSize: 14, textAlign: 'center', background: '#f8d7da', padding: '8px 16px', borderRadius: 8 }}>{error}</div>}
    </div>
  );
}