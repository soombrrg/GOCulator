import React from 'react';
import type { Calculation } from '../../services/api';
import './History.css';

interface HistoryProps {
    calculations: Calculation[];
    onSelect: (id: string) => void;
    onDelete: (id: string, e: React.MouseEvent) => void;
    selectedId: string | null;
}

const History: React.FC<HistoryProps> = ({ calculations, onSelect, onDelete, selectedId }) => {
    return (
        <div className="history-container">
            <h2>History</h2>
            <div className="history-list">
                {calculations.length === 0 ? (
                    <div className="no-history">No calculations yet</div>
                ) : (
                    calculations.slice().reverse().map((calc) => (
                        <div
                            key={calc.id}
                            className={`history-item ${selectedId === calc.id ? 'selected' : ''}`}
                            onClick={() => onSelect(calc.id)}
                        >
                            <div className="history-expression">{calc.expression}</div>
                            <div className="history-result">= {calc.result}</div>
                            <button
                                className="delete-btn"
                                onClick={(e) => onDelete(calc.id, e)}
                                title="Delete"
                            >
                                ×
                            </button>
                        </div>
                    ))
                )}
            </div>
        </div>
    );
};

export default History;
