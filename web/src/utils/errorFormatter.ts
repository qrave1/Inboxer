/**
 * Форматирует ошибку для отображения в уведомлениях.
 * В dev режиме показывает полную информацию об ошибке.
 */
export function formatError(error: unknown): string {
  const isDev = import.meta.env.DEV;

  // Проверяем, является ли это axios ошибкой
  if (error && typeof error === 'object' && 'isAxiosError' in error && error.isAxiosError) {
    const axiosError = error as any;
    const message = axiosError.message || 'Ошибка запроса';
    
    if (isDev) {
      const responseData = axiosError.response?.data;
      const status = axiosError.response?.status;
      const statusText = axiosError.response?.statusText;
      const config = axiosError.config;
      
      let details = `[Axios Error] ${message}`;
      
      if (status) {
        details += `\n\nStatus: ${status} ${statusText || ''}`;
      }
      
      if (config) {
        const method = config.method?.toUpperCase() || 'GET';
        const url = config.url || '';
        const baseURL = config.baseURL || '';
        const fullUrl = baseURL ? `${baseURL}${url}` : url;
        details += `\n\nRequest: ${method} ${fullUrl}`;
        
        if (config.params) {
          details += `\n\nParams: ${JSON.stringify(config.params, null, 2)}`;
        }
      }
      
      if (responseData) {
        if (typeof responseData === 'object') {
          details += `\n\nResponse Data:\n${JSON.stringify(responseData, null, 2)}`;
        } else {
          details += `\n\nResponse Data: ${responseData}`;
        }
      }
      
      if (axiosError.stack) {
        details += `\n\nStack:\n${axiosError.stack}`;
      }
      
      return details;
    }
    
    // В production для axios ошибок показываем более понятное сообщение
    if (axiosError.response?.data?.error) {
      return axiosError.response.data.error;
    }
    if (axiosError.response?.status) {
      return `Ошибка ${axiosError.response.status}: ${message}`;
    }
    return message;
  }

  if (error instanceof Error) {
    if (isDev) {
      // В dev режиме показываем полную информацию
      const stack = error.stack ? `\n\nStack:\n${error.stack}` : '';
      const name = error.name ? `[${error.name}] ` : '';
      return `${name}${error.message}${stack}`;
    }
    // В production показываем только сообщение
    return error.message;
  }

  if (typeof error === 'string') {
    return error;
  }

  if (error && typeof error === 'object' && 'message' in error) {
    const message = String(error.message);
    if (isDev) {
      // Показываем весь объект ошибки в dev режиме
      try {
        return `${message}\n\nFull error: ${JSON.stringify(error, Object.getOwnPropertyNames(error), 2)}`;
      } catch {
        return message;
      }
    }
    return message;
  }

  if (isDev) {
    return `Неизвестная ошибка: ${JSON.stringify(error)}`;
  }

  return 'Произошла неизвестная ошибка';
}

