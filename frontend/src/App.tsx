import type { FC } from 'react';
import { Calculator } from './components/Calculator';
import './App.css';

/**
 * Root application component rendering the centered calculator interface.
 */
export const App: FC = () => {
  return (
    <main className="app-shell">
      <Calculator />
    </main>
  );
};

export default App;
