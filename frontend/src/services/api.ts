const API = process.env.API_URL ?? 'http://127.0.0.1:8080';

export const get = (path: string) => fetch(API + path);
