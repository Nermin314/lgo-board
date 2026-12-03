import { createContext, useContext } from 'react';

// The palette, matching features.Labels on the server.
export const LABELS = {
    red: 'bg-red-500',
    amber: 'bg-amber-400',
    green: 'bg-emerald-500',
    blue: 'bg-sky-500',
    violet: 'bg-violet-500',
} as const;

export type Label = keyof typeof LABELS;

// Whether the board has the card-labels feature flag.
export const LabelsOn = createContext(false);

export const useLabelsOn = () => useContext(LabelsOn);
