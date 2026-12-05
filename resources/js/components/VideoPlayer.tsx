import { useEffect, useRef, useState, type CSSProperties, type KeyboardEvent } from 'react';
import Icon from './Icon';

type Props = { src: string; title: string; poster?: string; autoPlay?: boolean; onError?: () => void };
type Video = HTMLVideoElement & { webkitEnterFullscreen?: () => void };

export default function VideoPlayer(props: Props) {
    return <Player key={props.src} {...props} />;
}

function clock(seconds: number) {
    const value = Math.max(0, Math.floor(Number.isFinite(seconds) ? seconds : 0));
    const hours = Math.floor(value / 3600);
    return `${hours ? `${hours}:` : ''}${hours ? String(Math.floor(value / 60) % 60).padStart(2, '0') : Math.floor(value / 60)}:${String(value % 60).padStart(2, '0')}`;
}

function Player({ src, title, poster, autoPlay = false, onError }: Props) {
    const video = useRef<Video>(null);
    const player = useRef<HTMLDivElement>(null);
    const [playing, setPlaying] = useState(false);
    const [time, setTime] = useState(0);
    const [duration, setDuration] = useState(0);
    const [volume, setVolume] = useState(1);
    const [muted, setMuted] = useState(false);
    const [fullscreen, setFullscreen] = useState(false);
    const [canFullscreen, setCanFullscreen] = useState(false);
    const [waiting, setWaiting] = useState(false);
    const [error, setError] = useState('');
    useEffect(() => {
        const change = () => setFullscreen(document.fullscreenElement === player.current);
        document.addEventListener('fullscreenchange', change);
        return () => document.removeEventListener('fullscreenchange', change);
    }, []);
    async function toggle() {
        const media = video.current;
        if (!media) return;
        if (!media.paused) return media.pause();
        try {
            await media.play();
            setError('');
        } catch {
            setError('Playback could not start. Press Play to try again.');
        }
    }
    function seek(value: number) {
        if (!video.current || !duration) return;
        video.current.currentTime = Math.max(0, Math.min(duration, value));
        setTime(video.current.currentTime);
    }
    function mute() {
        if (!video.current) return;
        const silent = video.current.muted || video.current.volume === 0;
        if (silent && video.current.volume === 0) video.current.volume = 1;
        video.current.muted = !silent;
    }
    async function expand() {
        try {
            if (document.fullscreenElement === player.current) await document.exitFullscreen();
            else if (document.fullscreenEnabled && player.current?.requestFullscreen)
                await player.current.requestFullscreen();
            else video.current?.webkitEnterFullscreen?.();
        } catch {
            setError('Fullscreen is unavailable in this browser.');
        }
    }
    function keys(event: KeyboardEvent<HTMLDivElement>) {
        if (event.target !== event.currentTarget && event.target !== video.current) return;
        if (event.metaKey || event.ctrlKey || event.altKey || event.nativeEvent.isComposing) return;
        if (event.key === ' ' || event.key.toLowerCase() === 'k') {
            event.preventDefault();
            void toggle();
        } else if (event.key === 'ArrowRight' || event.key === 'ArrowLeft') {
            event.preventDefault();
            seek(time + (event.key === 'ArrowRight' ? 5 : -5));
        } else if (event.key.toLowerCase() === 'm') {
            event.preventDefault();
            mute();
        } else if (event.key.toLowerCase() === 'f' && canFullscreen) {
            event.preventDefault();
            void expand();
        }
    }
    const rangeStyle = (value: number): CSSProperties => ({ '--range-fill': `${value}%` }) as CSSProperties;
    return (
        <div
            ref={player}
            className="video-player"
            role="group"
            aria-label={`Video player: ${title}`}
            tabIndex={0}
            onKeyDown={keys}
        >
            <div className="video-surface">
                <video
                    ref={video}
                    src={src}
                    poster={poster}
                    playsInline
                    autoPlay={autoPlay}
                    preload="metadata"
                    aria-label={title}
                    onLoadedMetadata={() => {
                        setDuration(Number.isFinite(video.current?.duration) ? video.current!.duration : 0);
                        setCanFullscreen(Boolean(document.fullscreenEnabled || video.current?.webkitEnterFullscreen));
                    }}
                    onDurationChange={() =>
                        setDuration(Number.isFinite(video.current?.duration) ? video.current!.duration : 0)
                    }
                    onTimeUpdate={() => setTime(video.current?.currentTime || 0)}
                    onPlay={() => setPlaying(true)}
                    onPlaying={() => {
                        setPlaying(true);
                        setWaiting(false);
                    }}
                    onPause={() => {
                        setPlaying(false);
                        setWaiting(false);
                    }}
                    onEnded={() => {
                        setPlaying(false);
                        setWaiting(false);
                    }}
                    onWaiting={() => setWaiting(true)}
                    onCanPlay={() => setWaiting(false)}
                    onVolumeChange={() => {
                        setMuted(Boolean(video.current?.muted));
                        setVolume(video.current?.volume ?? 1);
                    }}
                    onError={() => {
                        setError('This video could not be loaded. Download the original to play it.');
                        setWaiting(false);
                        onError?.();
                    }}
                />
                {!playing && !error && (
                    <button type="button" className="video-start" aria-label="Play video" onClick={() => void toggle()}>
                        <Icon name="play" />
                    </button>
                )}
                {waiting && playing && (
                    <span className="video-loading" role="status">
                        Loading video…
                    </span>
                )}
            </div>
            <div className="video-controls">
                <input
                    className="video-seek"
                    type="range"
                    min="0"
                    max={duration || 1}
                    step="0.1"
                    value={Math.min(time, duration || 1)}
                    disabled={!duration}
                    aria-label="Seek video"
                    aria-valuetext={`${clock(time)} of ${clock(duration)}`}
                    style={rangeStyle(duration ? (time / duration) * 100 : 0)}
                    onChange={(event) => seek(Number(event.target.value))}
                />
                <div className="video-control-row">
                    <button
                        type="button"
                        className="video-control"
                        aria-label={playing ? 'Pause' : 'Play'}
                        onClick={() => void toggle()}
                    >
                        <Icon name={playing ? 'pause' : 'play'} />
                    </button>
                    <span className="video-time">
                        {clock(time)} <span>/ {clock(duration)}</span>
                    </span>
                    <div className="video-volume">
                        <button
                            type="button"
                            className="video-control"
                            aria-label={muted || volume === 0 ? 'Unmute' : 'Mute'}
                            onClick={mute}
                        >
                            <Icon name={muted || volume === 0 ? 'muted' : 'volume'} />
                        </button>
                        <input
                            type="range"
                            min="0"
                            max="1"
                            step="0.05"
                            value={muted ? 0 : volume}
                            aria-label="Volume"
                            aria-valuetext={`${Math.round((muted ? 0 : volume) * 100)}%`}
                            style={rangeStyle((muted ? 0 : volume) * 100)}
                            onChange={(event) => {
                                if (video.current) {
                                    video.current.volume = Number(event.target.value);
                                    video.current.muted = false;
                                }
                            }}
                        />
                    </div>
                    {canFullscreen && (
                        <button
                            type="button"
                            className="video-control"
                            aria-label={fullscreen ? 'Exit fullscreen' : 'Enter fullscreen'}
                            onClick={() => void expand()}
                        >
                            <Icon name={fullscreen ? 'collapse' : 'expand'} />
                        </button>
                    )}
                </div>
            </div>
            {error && (
                <p className="video-error" role="status">
                    {error}
                </p>
            )}
        </div>
    );
}
