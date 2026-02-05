import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
import { resolve } from 'path';
export default defineConfig({
    plugins: [vue()],
    resolve: {
        alias: {
            '@': resolve(__dirname, 'src')
        }
    },
    server: {
        host: '0.0.0.0',
        port: 23301,
        proxy: {
            '/api': {
                target: 'http://localhost:23300',
                changeOrigin: true
            }
        }
    }
});
