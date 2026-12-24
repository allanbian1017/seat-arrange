import '../style.css';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { LanguageProvider } from '../language.tsx';
import { SignIn } from './SignIn.tsx';

const root = document.getElementById('root');
if (!root) throw new Error('sign-in.html has no #root');
createRoot(root).render(<StrictMode><LanguageProvider><SignIn /></LanguageProvider></StrictMode>);
