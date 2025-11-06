import {retrieveLaunchParams} from '@tma.js/sdk';

let telegramUserId: number | null = null;

// Функция для парсинга initData строки вручную
function parseInitDataString(initData: string): { user?: { id?: number } } | null {
    try {
        const params = new URLSearchParams(initData);
        const userStr = params.get('user');
        if (userStr) {
            const user = JSON.parse(decodeURIComponent(userStr));
            return {user};
        }
    } catch (e) {
        // Игнорируем ошибки парсинга
    }
    return null;
}

export const initTelegram = () => {
    try {
        // Способ 1: Прямой доступ через window.Telegram.WebApp (самый надежный)
        const tg = (window as any).Telegram?.WebApp;
        if (tg) {
            tg.ready();
            tg.expand();

            // Пробуем получить данные через initDataUnsafe (самый простой способ)
            if (tg.initDataUnsafe?.user?.id) {
                telegramUserId = tg.initDataUnsafe.user.id;
                return telegramUserId;
            }

            // Если initDataUnsafe пустой, пробуем парсить initData строку
            if (tg.initData && typeof tg.initData === 'string') {
                const parsed = parseInitDataString(tg.initData);
                if (parsed?.user?.id) {
                    telegramUserId = parsed.user.id;
                    return telegramUserId;
                }
            }
        }

        // Способ 2: Используем retrieveLaunchParams из SDK
        try {
            const launchParams = retrieveLaunchParams();

            // Проверяем initDataRaw (строка) и парсим её
            if (launchParams?.initDataRaw && typeof launchParams.initDataRaw === 'string') {
                const parsed = parseInitDataString(launchParams.initDataRaw);
                if (parsed?.user?.id) {
                    telegramUserId = parsed.user.id;
                    return telegramUserId;
                }
            }

            // Пробуем получить из initData объекта напрямую
            const initData = launchParams?.initData as any;
            if (initData?.user?.id) {
                telegramUserId = initData.user.id as number;
                return telegramUserId;
            }
        } catch (sdkError) {
            // Игнорируем ошибки SDK
        }
    } catch (error) {
        // Игнорируем ошибки инициализации
    }

    return null;
};

export const getTelegramUserId = (): number | null => {
    return telegramUserId;
};
