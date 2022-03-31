import React from 'react';
import { Asset } from './features/asset/Asset';
import './App.css';
import PrimaryAppBar from './features/utility/App.Bar';

function App() {
  return (
    <div className="App">
      <header className="App-header">
        <PrimaryAppBar />
        <Asset />
      </header>
    </div>
  );
}

export default App;
