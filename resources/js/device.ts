export {
    deviceStore,
    clearDevice,
    removeDownload,
    saveDownload,
    storeMedia,
    rememberReading,
    onDeviceClear,
    useOwner,
} from '../../public/assets/device-store.js?v=16';
export { shareStore } from '../../public/assets/share-store.js';
export { requestJSON, sendWithProgress, uploadFile } from '../../public/assets/uploads.js?v=16';
export function announce(message: string) {
    window.dispatchEvent(new CustomEvent('stash:toast', { detail: message }));
}
export let deviceReady: Promise<void> = Promise.resolve();
export function prepareDevice(task: Promise<void>) {
    deviceReady = task.catch(() => {});
}
export type Shared = {
    user: { id: number; name: string; email: string; avatar_url?: string } | null;
    csrf: string;
    status: string | null;
    signedOut: boolean | null;
    title: string;
    revision: number;
};
export type Item = {
    id: number;
    title: string;
    description: string | null;
    notes: string | null;
    category: string | null;
    tags: string[];
    extension: string;
    type: 'link' | 'image' | 'video' | 'file';
    url: string | null;
    source: string;
    created_at: string;
    href: string;
    file_url: string;
    preview_url: string;
    previewable: boolean;
    has_file: boolean;
    has_article: boolean;
    original_name: string | null;
    readable_size: string;
    processing: boolean;
    preview_error: string | null;
    ai_error?: string | null;
};
