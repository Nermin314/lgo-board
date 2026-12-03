export interface User {
    id: number;
    name: string;
    email: string;
}

export interface SharedProps {
    name: string;
    status: string | null;
    auth: { user: User | null };
    errors: Record<string, string>;
    [key: string]: unknown;
}

export type Role = 'owner' | 'editor' | 'viewer';

export interface Card {
    id: number;
    column_id: number;
    title: string;
    body: string | null;
    position: string;
    version: number;
    labels: string[] | null;
}

export interface Column {
    id: number;
    name: string;
    position: string;
    cards: Card[];
}
