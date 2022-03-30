import React from 'react';
import { Lab } from './features/lab/Lab';
import './App.css';
import PrimaryAppBar from './features/utility/App.Bar';

function App() {
  return (
    <div className="App">
      <header className="App-header">
        <PrimaryAppBar />
        <Lab />
      </header>
    </div>
  );
}

export default App;
