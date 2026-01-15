import React, { useState } from 'react';
import './Calculator.css';

interface CalculatorProps {
    initialExpression: string;
    initialResult: string;
    onCalculate: (expression: string) => Promise<string>;
    onClear: () => void;
}

const Calculator: React.FC<CalculatorProps> = ({ initialExpression, initialResult, onCalculate, onClear }) => {
    const [expression, setExpression] = useState('');
    const [result, setResult] = useState('');
    const [error, setError] = useState('');

    React.useEffect(() => {
        if (initialExpression !== '') {
            setExpression(initialExpression);
            setError('');
        }
        if (initialResult !== '') {
            setResult(initialResult);
        } else {
            setResult('');
        }
    }, [initialExpression, initialResult]);

    const handleButtonClick = (value: string) => {
        if (result !== '' && !['+', '-', '*', '/'].includes(value)) {
            setExpression(value);
            setResult('');
            setError('');
        } else if (result !== '' && ['+', '-', '*', '/'].includes(value)) {
            setExpression(result + value);
            setResult('');
            setError('');
        } else {
            setExpression((prev) => prev + value);
            setError('');
        }
    };

    const handleClear = () => {
        setExpression('');
        setResult('');
        setError('');
        onClear(); // Notify parent to clear selection
    };

    const handleDelete = () => {
        setExpression((prev) => prev.slice(0, -1));
    };

    const handleCalculate = async () => {
        if (!expression) return;
        try {
            const res = await onCalculate(expression);
            setResult(res);
            setError('');
        } catch (err) {
            console.error(err);
            setError('Error');
            setResult('');
        }
    };

    const renderExpression = () => {
        if (!expression) return null;

        const parts = expression.split(/([+\-*/])/);

        return parts.map((part, index) => {
            if (['+', '-', '*', '/'].includes(part)) {
                return <span key={index} className="operator">{part === '*' ? '×' : part === '/' ? '÷' : part}</span>;
            }
            return <span key={index}>{part}</span>;
        });
    };

    return (
        <div className="calculator">
            <div className="display">
                <div className="display-menu">=</div>
                <div className="display-content">
                    <div className="result">{error || result || '0'}</div>
                    <div className="expression">{renderExpression()}</div>
                </div>
            </div>
            <div className="keypad">
                <button className="btn-clear" onClick={handleClear}>C</button>
                <button className="btn-delete" onClick={handleDelete}>⌫</button>
                <button className="btn-op" onClick={() => handleButtonClick('/')}>/</button>
                <button className="btn-op" onClick={() => handleButtonClick('*')}>*</button>

                <button onClick={() => handleButtonClick('7')}>7</button>
                <button onClick={() => handleButtonClick('8')}>8</button>
                <button onClick={() => handleButtonClick('9')}>9</button>
                <button className="btn-op" onClick={() => handleButtonClick('-')}>-</button>

                <button onClick={() => handleButtonClick('4')}>4</button>
                <button onClick={() => handleButtonClick('5')}>5</button>
                <button onClick={() => handleButtonClick('6')}>6</button>
                <button className="btn-op" onClick={() => handleButtonClick('+')}>+</button>

                <button onClick={() => handleButtonClick('1')}>1</button>
                <button onClick={() => handleButtonClick('2')}>2</button>
                <button onClick={() => handleButtonClick('3')}>3</button>
                <button className="btn-equals" onClick={handleCalculate}>=</button>

                <button className="btn-zero" onClick={() => handleButtonClick('0')}>0</button>
                <button onClick={() => handleButtonClick('.')}>.</button>
            </div>
        </div>
    );
};

export default Calculator;
