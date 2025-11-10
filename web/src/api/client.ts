import axios from 'axios';
import type {InboxItem, UpdateCategoryRequest} from '../types';

const API_BASE_URL = import.meta.env.VITE_API_URL;

const api = axios.create({
    baseURL: API_BASE_URL,
    headers: {
        'Content-Type': 'application/json',
    },
});

export const inboxApi = {
    listItems: async (userId: number, limit: number = 10): Promise<InboxItem[]> => {
        const response = await api.get<InboxItem[]>('/api/items', {
            params: {user_id: userId, limit},
        });
        return response.data;
    },

    getItem: async (id: string, userId: number): Promise<InboxItem> => {
        const response = await api.get<InboxItem>(`/api/items/${id}`, {
            params: {user_id: userId},
        });
        return response.data;
    },

    updateCategory: async (id: string, category: string, userId: number): Promise<InboxItem> => {
        const response = await api.patch<InboxItem>(
            `/api/items/${id}/category`,
            {category} as UpdateCategoryRequest,
            {
                params: {user_id: userId},
            }
        );
        return response.data;
    },

    updateText: async (id: string, text: string, userId: number): Promise<InboxItem> => {
        const response = await api.patch<InboxItem>(
            `/api/items/${id}`,
            {text},
            {
                params: {user_id: userId},
            }
        );
        return response.data;
    },

    updateStatus: async (id: string, status: string, userId: number): Promise<InboxItem> => {
        const response = await api.patch<InboxItem>(
            `/api/items/${id}/status`,
            {status},
            {
                params: {user_id: userId},
            }
        );
        return response.data;
    },

        deleteItem: async (id: string, userId: number): Promise<void> => {

            await api.delete(`/api/items/${id}`, {

                params: {user_id: userId},

            });

        },

    

        updateRemindAt: async (id: string, remindAt: Date, userId: number): Promise<InboxItem> => {

            const response = await api.patch<InboxItem>(

                `/http/items/${id}/remind_at`,

                { remind_at: remindAt },

                {

                    params: { user_id: userId },

                }

            );

            return response.data;

        },

    };

