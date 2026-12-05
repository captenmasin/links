// Keep the existing database so pending shares survive the Stash rename.
const database = () => new Promise((resolve, reject) => {
    const request = indexedDB.open('later-shares', 1);
    request.onupgradeneeded = () => request.result.createObjectStore('shares', { keyPath: 'id' });
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
});

export async function shareStore(action, value) {
    const db = await database();
    try {
        return await new Promise((resolve, reject) => {
            const transaction = db.transaction('shares', action === 'get' ? 'readonly' : 'readwrite');
            const store = transaction.objectStore('shares');
            const request = store[action](value);
            let result;
            request.onsuccess = () => { result = request.result; };
            transaction.oncomplete = () => resolve(result);
            transaction.onerror = () => reject(transaction.error);
            transaction.onabort = () => reject(transaction.error || new Error('Local storage is unavailable.'));
        });
    } finally {
        db.close();
    }
}
