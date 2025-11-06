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
    // Функция для инициализации Telegram с повторными попытками
    const initWithRetry = (attempts = 0) => {
      const maxAttempts = 10;
      const delay = 100; // 100ms между попытками
      
      const tg = (window as any).Telegram?.WebApp;
      
      if (tg) {
        // Вызываем ready() чтобы уведомить Telegram о готовности
        tg.ready();
        tg.expand();
        
        // Пробуем инициализировать
        const userId = initTelegram();
        
        // Если не получилось и есть попытки, пробуем еще раз
        if (!userId && attempts < maxAttempts) {
          setTimeout(() => initWithRetry(attempts + 1), delay);
          return;
        }
        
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
        // Если Telegram Web App недоступен, пробуем инициализировать через SDK
        const userId = initTelegram();
        
        // Если не получилось и есть попытки, пробуем еще раз
        if (!userId && attempts < maxAttempts) {
          setTimeout(() => initWithRetry(attempts + 1), delay);
        }
      }
    };
    
    // Начинаем инициализацию с небольшой задержкой для гарантии готовности Telegram
    const timeoutId = setTimeout(() => {
      initWithRetry();
    }, 50);
    
    return () => {
      clearTimeout(timeoutId);
    };
  }, []);

  return (
    <MantineProvider theme={theme} defaultColorScheme="dark">
      <Notifications position="top-center" />
      <InboxBoard />
    </MantineProvider>
  );
}

export default App;
