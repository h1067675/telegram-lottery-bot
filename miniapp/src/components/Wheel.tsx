import { useEffect, useMemo, useState, useRef } from 'react';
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

// Генератор звука щелчка (короткий, низкочастотный)
class ClickSoundGenerator {
  private audioContext: AudioContext | null = null;

  private getAudioContext(): AudioContext {
    if (!this.audioContext) {
      this.audioContext = new (window.AudioContext || (window as any).webkitAudioContext)();
    }
    return this.audioContext;
  }

  playClick() {
    try {
      const ctx = this.getAudioContext();
      const oscillator = ctx.createOscillator();
      const gainNode = ctx.createGain();

      oscillator.connect(gainNode);
      gainNode.connect(ctx.destination);

      oscillator.frequency.value = 200;
      oscillator.type = 'triangle';
      
      gainNode.gain.setValueAtTime(0.4, ctx.currentTime);
      gainNode.gain.exponentialRampToValueAtTime(0.01, ctx.currentTime + 0.02);

      oscillator.start(ctx.currentTime);
      oscillator.stop(ctx.currentTime + 0.02);
    } catch (e) {
      console.warn('Не удалось воспроизвести звук щелчка:', e);
    }
  }
}

export function Wheel({ lotteryId }: WheelProps) {
  const [shuffledSectors, setShuffledSectors] = useState<Sector[]>([]);
  const [rotation, setRotation] = useState(0);
  const [spinning, setSpinning] = useState(false);
  const [result, setResult] = useState<SpinResponse | null>(null);
  const [spinsLeft, setSpinsLeft] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [soundEnabled, setSoundEnabled] = useState(true);
  
  const lastSectorIndexRef = useRef<number>(-1);
  const clickSoundRef = useRef<ClickSoundGenerator | null>(null);
  const animationFrameRef = useRef<number | undefined>(undefined);
  const targetRotationRef = useRef<number>(0);
  const startRotationRef = useRef<number>(0);
  const startTimeRef = useRef<number>(0);

  if (!clickSoundRef.current) {
    clickSoundRef.current = new ClickSoundGenerator();
  }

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

  // Анимация через requestAnimationFrame для идеальной синхронизации звука
  useEffect(() => {
    if (!spinning) return;

    const duration = 4000; // 4 секунды

    const animate = () => {
      const elapsed = Date.now() - startTimeRef.current;
      const progress = Math.min(elapsed / duration, 1);
      
      // Easing: cubic-bezier(0.17, 0.67, 0.12, 0.99) approximation
      const easeOut = 1 - Math.pow(1 - progress, 3);
      const currentRotation = startRotationRef.current + (targetRotationRef.current - startRotationRef.current) * easeOut;
      
      setRotation(currentRotation);
      
      // Определяем текущий сектор под стрелкой
      const normalized = ((currentRotation % 360) + 360) % 360;
      const raw = (-sectorAngle / 2 - normalized) / sectorAngle;
      const currentSectorIndex = Math.floor(((raw % shuffledSectors.length) + shuffledSectors.length) % shuffledSectors.length);
      
      if (currentSectorIndex !== lastSectorIndexRef.current) {
        lastSectorIndexRef.current = currentSectorIndex;
        
        if (soundEnabled && clickSoundRef.current) {
          clickSoundRef.current.playClick();
        }
        
        if (navigator.vibrate) {
          navigator.vibrate(20);
        }
      }
      
      if (progress < 1) {
        animationFrameRef.current = requestAnimationFrame(animate);
      }
    };

    animationFrameRef.current = requestAnimationFrame(animate);

    return () => {
      if (animationFrameRef.current) {
        cancelAnimationFrame(animationFrameRef.current);
      }
    };
  }, [spinning, shuffledSectors, sectorAngle, soundEnabled]);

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
    lastSectorIndexRef.current = -1;

    try {
      const spinResp = await doSpin(lotteryId);
      const newRotation = rotation + spinResp.target_angle;
      
      // Запускаем анимацию через requestAnimationFrame
      startRotationRef.current = rotation;
      targetRotationRef.current = newRotation;
      startTimeRef.current = Date.now();

      setTimeout(async () => {
        try {
          await confirmSpin(spinResp.spin_id, findLandedSectorId(newRotation, shuffledSectors, sectorAngle));
          setResult(spinResp);
          setSpinsLeft(spinResp.spins_left);
          setRotation(newRotation);
          
          // Виброотклик при остановке
          if (navigator.vibrate) {
            navigator.vibrate([50, 50, 50]);
          }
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
      {/* Переключатель звука */}
      <button
        onClick={() => setSoundEnabled(!soundEnabled)}
        style={{
          position: 'absolute',
          top: 10,
          right: 10,
          padding: '8px 12px',
          fontSize: 20,
          background: 'rgba(255,255,255,0.9)',
          border: 'none',
          borderRadius: 8,
          cursor: 'pointer',
          zIndex: 20,
        }}
      >
        {soundEnabled ? '🔊' : '🔇'}
      </button>

      <div style={{ position: 'relative', width: size, height: size }}>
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
            // CSS transition убран, так как анимацией теперь управляет requestAnimationFrame
          }}
        >
          {sectorPaths.map((item, i) => (
            <g key={i}>
              <path d={item.path} fill={COLORS[i % COLORS.length]} stroke="#fff" strokeWidth="2" />
              
              {/* Текст по радиусу: от центра к краю (ваша проверенная логика) */}
              <g transform={`translate(${radius}, ${radius}) rotate(${item.textAngle}) translate(0, -${radius * 0.5}) rotate(-90)`}>
                <text
                  textAnchor="middle"
                  dominantBaseline="middle"
                  fontSize={item.fontSize}
                  fontWeight="bold"
                  fill="#333"
                  style={{ textShadow: '0px 1px 2px rgba(255,255,255,0.8)' }}
                >
                  {item.sector.prize_name.length > 16 
                    ? item.sector.prize_name.slice(0, 15) + '…' 
                    : item.sector.prize_name}
                </text>
              </g>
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