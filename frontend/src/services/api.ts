import axios from 'axios';

const API_BASE_URL = '/api/v1';

export interface Calculation {
    id: string;
    expression: string;
    result: string;
}

export interface CalculationRequest {
    expression: string;
}

const api = axios.create({
    baseURL: API_BASE_URL,
    headers: {
        'Content-Type': 'application/json',
    },
});

export const getCalculations = async (): Promise<Calculation[]> => {
    const response = await api.get<Calculation[]>('/calculations');
    return response.data;
};

export const createCalculation = async (expression: string): Promise<Calculation> => {
    const response = await api.post<Calculation>('/calculations', { expression });
    return response.data;
};

export const getCalculation = async (id: string): Promise<Calculation> => {
    const response = await api.get<Calculation>(`/calculations/${id}`);
    return response.data;
};

export const updateCalculation = async (id: string, expression: string): Promise<Calculation> => {
    const response = await api.patch<Calculation>(`/calculations/${id}`, { expression });
    return response.data;
};

export const deleteCalculation = async (id: string): Promise<void> => {
    await api.delete(`/calculations/${id}`);
};

export default api;
