import Dialog from './Dialog';
import { useEffect, useRef, useState } from 'react';
import Icon from './Icon';
type InstallPrompt = Event & { prompt(): Promise<void>; userChoice: Promise<{ outcome: string }> };
export default function InstallHelp() {
    const dialog = useRef<HTMLDialogElement>(null);
    const prompt = useRef<InstallPrompt | null>(null);
    const [installable, setInstallable] = useState(false);
    const [status, setStatus] = useState('');
    useEffect(() => {
        const before = (event: Event) => {
            event.preventDefault();
            prompt.current = event as InstallPrompt;
            setInstallable(true);
        };
        const installed = () => {
            prompt.current = null;
            setInstallable(false);
        };
        const open = () => dialog.current?.showModal();
        window.addEventListener('beforeinstallprompt', before);
        window.addEventListener('appinstalled', installed);
        window.addEventListener('stash:install', open);
        return () => {
            window.removeEventListener('beforeinstallprompt', before);
            window.removeEventListener('appinstalled', installed);
            window.removeEventListener('stash:install', open);
        };
    }, []);
    return (
        <Dialog ref={dialog} id="install-help" aria-labelledby="install-title">
            <div className="dialog-heading">
                <h1 id="install-title">Install and share to Stash</h1>
                <button className="icon-button" aria-label="Close" onClick={() => dialog.current?.close()}>
                    <Icon name="close" />
                </button>
            </div>
            <p className="dialog-description">
                Install Stash using your browser’s install or Add to Home Screen option.
            </p>
            <div className="help-block">
                <Icon name="upload" />
                <div>
                    <h2>Save from other apps</h2>
                    <p>
                        After installation, supported browsers can show Stash in your device’s share menu. Choose Stash
                        to save a link, image, video, or file.
                    </p>
                </div>
            </div>
            <div className="help-block">
                <Icon name="link" />
                <div>
                    <h2>Paste or upload anytime</h2>
                    <p>On browsers without share targets, paste a link or upload a file using Save item.</p>
                </div>
            </div>
            <button
                className="button primary"
                id="install-app"
                hidden={!installable}
                onClick={() => {
                    void (async () => {
                        try {
                            const current = prompt.current;
                            if (!current) return;
                            await current.prompt();
                            setStatus(
                                (await current.userChoice).outcome === 'accepted'
                                    ? 'Stash is installed.'
                                    : 'Installation canceled.',
                            );
                            setInstallable(false);
                        } catch {
                            setStatus('Use your browser’s install option.');
                        }
                    })();
                }}
            >
                <Icon name="download" />
                Install Stash
            </button>
            <p id="install-status" role="status" className="field-hint">
                {status}
            </p>
        </Dialog>
    );
}
