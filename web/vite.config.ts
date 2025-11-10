import {defineConfig} from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
    plugins: [react()],
    server: {
        port: 3001,
        host: true,
        origin: 'https://heron-apt-sunfish.ngrok-free.app',
    },
    build: {
        outDir: 'dist',
    },
});
