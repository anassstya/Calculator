import {useEffect, useState} from 'react'
import './App.css'

function App() {
    const [expression, setExpression] = useState("");
    const [result, setResult] = useState("");
    const [history, setHistory] = useState([]);
    const [editId, setEditId] = useState(null);
    const [justCalculated, setJustCalculated] = useState(false);

    const buttons = [
        '7', '8', '9', '/',
        '4', '5', '6', '*',
        '1', '2', '3', '-',
        '0', '.', '=', '+',
        'C',
    ];

    async function fetchHistory() {
        try {
            const res = await fetch("/calc/");
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            const data = await res.json();
            setHistory(Array.isArray(data) ? data : []);
        } catch (err) {
            console.error(err);
            setHistory([]); // fallback
        }
    }

    useEffect(() => {
        fetchHistory();
    }, []);

    async function sendPost(expr) {
        try {
            const res = await fetch("/calc/", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json"
                },
                body: JSON.stringify({ expression: expr })
            });

            const data = await res.json();
            setResult(data.result);
            fetchHistory();
        } catch (err) {
            console.error(err);
        }
    }

    function Edit(id) {
        const item = history.find(el => el.id === id);
        if (item) {
            setExpression(item.expression);
            setEditId(item.id);
            setResult(item.result);
        }

    }

    async function sendPatch(id, expr) {
        try {
            const res = await fetch(`/calc/${id}`, {
                method: "PATCH",
                headers: {
                    "Content-Type": "application/json"
                },
                body: JSON.stringify({ expression: expr })
            });

            const data = await res.json();
            setResult(data.result);

            setEditId(null);
            fetchHistory();

        } catch (err) {
            console.error(err);
        }
    }

    async function Delete(id) {
        try {
            const API_URL = "http://localhost:9000";
            const res = await fetch(`${API_URL}/calc/${id}`, { method: "DELETE" });
            if (!res.ok) {
                console.error("Delete failed:", res.status);
                return;
            }
            // just refresh history instead of reading res.json()
            fetchHistory();
            setEditId(null);
        } catch (err) {
            console.error(err);
        }
    }

    const handleClick = (btn) => {
        if (btn === 'C') {
            setExpression("");
            setResult("");
            setJustCalculated(false);
            setEditId(null);
            return;
        }

        if (btn === '=') {
            if (editId) {
                sendPatch(editId, expression);
            } else {
                sendPost(expression);
            }
            setJustCalculated(true);
            return;
        }

        if (justCalculated && !editId) {
            setExpression(btn);
            setResult("");
            setJustCalculated(false);
        } else {
            setExpression(prev => prev + btn);
        }
    }

    return (
        <div className="container">
            <h1>Calculator</h1>
            <div className="interface">
                <input className="expression"
                       placeholder="Expression"
                       value={expression}
                       onChange={(e) => setExpression(e.target.value)}
                ></input>
                <div className="result">{result || "Result"}</div>
                <div className="buttons">
                    {buttons.map((btn) => (
                        <button
                            onClick={() => handleClick(btn)}
                            className="buttons__item"
                            key={btn}
                        >
                            {btn}
                        </button>
                    ))}
                </div>
            </div>


            <h2>History</h2>
            <button className="btn__history" onClick={fetchHistory}>Update</button>
            <div className="history-block">
                {history.length === 0 ? (
                    <p>No history yet.</p>
                ) : (
                    <ul className="history-items">
                        {history.map(item => (
                            <li key={item.id} className="items">
                                <span className="item">{item.expression} = {item.result}</span>
                                <button onClick={() => Edit(item.id)}>Edit</button>
                                <button onClick={() => Delete(item.id)}>Delete</button>
                            </li>
                        ))}
                    </ul>
                )}
            </div>

        </div>

    )
}

export default App
