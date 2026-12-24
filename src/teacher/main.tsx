import '../style.css';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { LanguageProvider } from '../language.tsx';
import { ChartScreen } from './ChartScreen.tsx';

const root = document.getElementById('root');
if (!root) throw new Error('index.html has no #root');
createRoot(root).render(<StrictMode><LanguageProvider><ChartScreen /></LanguageProvider></StrictMode>);
