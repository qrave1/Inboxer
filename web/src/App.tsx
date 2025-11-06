import { MantineProvider } from '@mantine/core';
import { Notifications } from '@mantine/notifications';
import { useEffect } from 'react';
import { InboxBoard } from './components/InboxBoard';
import { initTelegram } from './utils/telegram';
import { theme } from './theme';
import '@mantine/core/styles.css';
import '@mantine/notifications/styles.css';

function App() {
  useEffect(() => {
    // Ждем готовности Telegram Web App
    const tg = (window as any).Telegram?.WebApp;
    
    if (tg) {
      // Вызываем ready() чтобы уведомить Telegram о готовности
      tg.ready();
      tg.expand();
      
      // Пробуем инициализировать сразу
      initTelegram();
      
      // Также подписываемся на события для обновления данных
      const handleEvent = () => {
        initTelegram();
      };
      
      tg.onEvent('viewportChanged', handleEvent);
      tg.onEvent('themeChanged', handleEvent);
      
      return () => {
        if (tg.offEvent) {
          tg.offEvent('viewportChanged', handleEvent);
          tg.offEvent('themeChanged', handleEvent);
        }
      };
    } else {
      // Если Telegram Web App недоступен (например, открыто в браузере), пробуем инициализировать через SDK
      initTelegram();
    }
  }, []);

  return (
    <MantineProvider theme={theme} defaultColorScheme="dark">
      <Notifications position="top-center" />
      <InboxBoard />
    </MantineProvider>
  );
}

export default App;
