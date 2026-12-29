import '../style.css';
import './student.css';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { LanguageProvider } from '../language.tsx';
import { StudentPage } from './StudentPage.tsx';

const root = document.getElementById('root');
if (!root) throw new Error('student.html has no #root');
createRoot(root).render(<StrictMode><LanguageProvider><StudentPage /></LanguageProvider></StrictMode>);
