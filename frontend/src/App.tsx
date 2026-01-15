import { useEffect, useState } from 'react';
import './App.css';
import Calculator from './components/Calculator/Calculator';
import History from './components/History/History';
import { getCalculations, createCalculation, updateCalculation, deleteCalculation, getCalculation, type Calculation } from './services/api';

function App() {
  const [calculations, setCalculations] = useState<Calculation[]>([]);
  const [selectedId, setSelectedId] = useState<string>('');
  const [selectedExpression, setSelectedExpression] = useState<string>('');
  const [selectedResult, setSelectedResult] = useState<string>('');

  const fetchCalculations = async () => {
    try {
      const data = await getCalculations();
      setCalculations(data);
    } catch (error) {
      console.error('Failed to fetch calculations:', error);
      setCalculations([]);
    }
  };

  useEffect(() => {
    fetchCalculations();
  }, []);

  const handleSelectCalculation = async (id: string) => {
    try {
      const calc = await getCalculation(id);
      setSelectedId(calc.id);
      setSelectedExpression(calc.expression);
      setSelectedResult(calc.result);
    } catch (error) {
      console.error("Failed to fetch calculation details", error);
    }
  };

  const handleDeleteCalculation = async (id: string, e: React.MouseEvent) => {
    e.stopPropagation();
    try {
      await deleteCalculation(id);
      if (selectedId === id) {
        handleClearSelection();
      }
      fetchCalculations();
    } catch (error) {
      console.error("Failed to delete calculation", error);
    }
  };

  const handleClearSelection = () => {
    setSelectedId('');
    setSelectedExpression('');
    setSelectedResult('');
  };

  const handleCalculate = async (expression: string): Promise<string> => {
    let result = '';
    if (selectedId) {
      // Update existing
      const updated = await updateCalculation(selectedId, expression);
      result = updated.result;
    } else {
      // Create new
      const created = await createCalculation(expression);
      result = created.result;
    }
    fetchCalculations();
    return result;
  };

  return (
    <div className="app-container">
      <h1 className="app-title">𝕲𝖔𝖈𝖚𝖑𝖆𝖙𝖔𝖗</h1>
      <div className="content-wrapper">
        <Calculator
          initialExpression={selectedExpression}
          initialResult={selectedResult}
          onCalculate={handleCalculate}
          onClear={handleClearSelection}
        />
        <History
          calculations={calculations}
          onSelect={handleSelectCalculation}
          onDelete={handleDeleteCalculation}
          selectedId={selectedId}
        />
      </div>
    </div>
  );
}

export default App;
