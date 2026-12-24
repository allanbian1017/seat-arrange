import '../style.css';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { LanguageProvider } from '../language.tsx';
import { App } from './App.tsx';
import { AskProvider } from './Ask.tsx';

const root = document.getElementById('root');
if (!root) throw new Error('index.html has no #root');
createRoot(root).render(<StrictMode><LanguageProvider><AskProvider><App /></AskProvider></LanguageProvider></StrictMode>);
