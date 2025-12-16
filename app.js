const go = new Go();
let wasmReady = false;
WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject).then((res) => {
  go.run(res.instance);
  wasmReady = true;
  initDemo();
}).catch((err) => {
  renderOut({ok:false, error: 'WASM load error: ' + err});
});

function renderOut(o) {
  const out = document.getElementById('out');
  if (typeof o === 'string') {
    out.textContent = o;
    return;
  }
  out.textContent = JSON.stringify(o, null, 2);
}

// Render an HTML table preview from a parsed model object
function renderTableFromModel(model){
  const container = document.getElementById('table-preview');
  if (!container) return;
  container.innerHTML = '';
  if (!model || !model.tables) return;
  const tnames = Object.keys(model.tables);
  if (tnames.length === 0) return;
  const tname = tnames[0];
  const table = model.tables[tname];
  if (!table || !table.columns) return;
  const cols = Object.keys(table.columns);
  const nrows = table.columns[cols[0]] ? table.columns[cols[0]].length : 0;
  const tbl = document.createElement('table');
  const thead = document.createElement('thead');
  const htr = document.createElement('tr');
  const th0 = document.createElement('th'); th0.textContent = tname; htr.appendChild(th0);
  for (const c of cols){ const th = document.createElement('th'); th.textContent = c; htr.appendChild(th); }
  thead.appendChild(htr); tbl.appendChild(thead);
  const tbody = document.createElement('tbody');
  for (let i=0;i<nrows;i++){
    const tr = document.createElement('tr');
    const rn = document.createElement('td'); rn.textContent = String(i); tr.appendChild(rn);
    for (const c of cols){ const td = document.createElement('td'); const val = table.columns[c][i]; td.textContent = (val===null?"BLANK":String(val)); tr.appendChild(td); }
    tbody.appendChild(tr);
  }
  tbl.appendChild(tbody);
  container.appendChild(tbl);
}

// Wire demo buttons
document.addEventListener('click', (ev)=>{
  const target = ev.target || ev.srcElement;
  if (!target) return;
  const btn = target.closest ? target.closest('.demo-btn') : null;
  if (!btn) return;
  const key = btn.getAttribute('data-demo');
  loadDemo(key);
});

function loadDemo(key){
  const demos = {
    'sales': {
      model: { tables: { Sales: { columns: { Amount: [100,200,50,75,300], Category: ["A","B","A","B","B"], Qty: [1,2,1,3,4] } } }, measures: { Umsatz: "SUM(Sales[Amount])" } },
      expr: 'SUM(Sales[Amount])'
    },
    'sales-qty': {
      model: { tables: { Sales: { columns: { Amount: [10,20,30], Category: ["X","Y","X"], Qty: [1,4,2] } } }, measures: { AvgQty: "AVERAGE(Sales[Qty])" } },
      expr: 'AVERAGE(Sales[Qty])'
    },
    'csv-sample': {
      model: null,
      expr: 'SUM(Uploaded[Amount])'
    }
  };
  // extend demos with richer realistic examples
  demos['retail-sales'] = {
    model: {
      tables: {
        Sales: { columns: {
          Date: ["2025-01-01","2025-01-02","2025-01-02","2025-01-03"],
          Store: ["Berlin","Berlin","Munich","Berlin"],
          Amount: [120.5, 85.0, 200.0, 50.0],
          Category: ["Gadgets","Gadgets","Furniture","Gadgets"]
        } }
      },
      measures: {
        TotalSales: "SUM(Sales[Amount])",
        SalesBerlin: "CALCULATE([TotalSales], Sales[Store] = \"Berlin\")",
        GadgetSales: "CALCULATE([TotalSales], Sales[Category] = \"Gadgets\")"
      }
    },
    expr: 'SalesBerlin'
  };
  demos['employees'] = {
    model: {
      tables: { Employees: { columns: { Name: ["Alice","Bob","Carol"], Dept: ["Eng","Sales","Eng"], Salary: [70000,50000,80000] } } },
      measures: { AvgSalary: "AVERAGE(Employees[Salary])", CountEng: "CALCULATE(COUNTROWS(Employees), Employees[Dept] = \"Eng\")" }
    },
    expr: 'AvgSalary'
  };
  demos['time-series'] = {
    model: {
      tables: { TS: { columns: { T: ["2025-01-01","2025-01-02","2025-01-03"], Value: [10,15,12] } } },
      measures: { SumValue: "SUM(TS[Value])" }
    },
    expr: 'SumValue'
  };
  const d = demos[key];
  if (!d) return;
  if (d.model) {
    document.getElementById('model').value = JSON.stringify(d.model, null, 2);
    document.getElementById('expr').value = d.expr || '';
    try{ renderTableFromModel(d.model); }catch(e){}
  } else {
    // special: CSV sample example create a small CSV and parse
    const csv = 'Name,Amount\nA,10\nB,20\nA,30\n';
    const rows = parseCSV(csv);
    const model = rowsToModel(rows, 'Uploaded');
    document.getElementById('model').value = JSON.stringify(model, null, 2);
    document.getElementById('expr').value = d.expr || '';
    try{ renderTableFromModel(model); }catch(e){}
  }
}

function initDemo(){
  const sampleModel = {
    tables: {
      Sales: { columns: { Amount: [100,200,50,75,300], Category: ["A","B","A","B","B"], Qty: [1,2,1,3,4] } }
    },
    measures: { Umsatz: "SUM(Sales[Amount])", UmsatzB: "CALCULATE([Umsatz], Sales[Category] = \"B\")" }
  };
  document.getElementById('model').value = JSON.stringify(sampleModel, null, 2);

  document.getElementById('eval').addEventListener('click', () => {
    if (!wasmReady) { renderOut('WASM not ready'); return; }
    const expr = document.getElementById('expr').value.trim();
    const modelJSON = document.getElementById('model').value;
    try {
      const res = daxEval(expr, modelJSON);
      renderOut(res);
      try{ const parsed = JSON.parse(modelJSON); renderTableFromModel(parsed); }catch(e){}
    } catch (e) {
      renderOut(String(e));
    }
  });

  const fileEl = document.getElementById('file');
  fileEl.addEventListener('change', (ev) => {
    const f = ev.target.files[0];
    if (!f) return;
    const reader = new FileReader();
    reader.onload = (e) => {
      const text = e.target.result;
      if (f.name.toLowerCase().endsWith('.json')) {
        // JSON model or array/object
        try {
          const parsed = JSON.parse(text);
          // If parsed looks like a model (has tables/measures) use directly
          if (parsed && (parsed.tables || parsed.measures)) {
            document.getElementById('model').value = JSON.stringify(parsed, null, 2);
            renderOut('Loaded model JSON');
            try{ renderTableFromModel(parsed); }catch(e){}
            return;
          }
          // If array of objects, convert to columns
          if (Array.isArray(parsed)) {
            const model = rowsToModel(parsed, document.getElementById('table-name').value || 'Uploaded');
            document.getElementById('model').value = JSON.stringify(model, null, 2);
            renderOut('Converted JSON array to model');
            try{ renderTableFromModel(model); }catch(e){}
            return;
          }
          // fallback: wrap object values
          const model = rowsToModel([parsed], document.getElementById('table-name').value || 'Uploaded');
          document.getElementById('model').value = JSON.stringify(model, null, 2);
          renderOut('Converted JSON to model');
          try{ renderTableFromModel(model); }catch(e){}
        } catch (err) {
          renderOut('JSON parse error: ' + err);
        }
      } else {
        // assume CSV
        try {
          const rows = parseCSV(String(text));
          const model = rowsToModel(rows, document.getElementById('table-name').value || 'Uploaded');
          document.getElementById('model').value = JSON.stringify(model, null, 2);
          renderOut('Parsed CSV into model');
          try{ renderTableFromModel(model); }catch(e){}
        } catch (err) {
          renderOut('CSV parse error: ' + err);
        }
      }
    };
    reader.readAsText(f);
  });
}

function rowsToModel(rows, tableName){
  // rows: array of objects or array of arrays (if CSV parsed with header)
  let cols = {};
  if (!rows || rows.length === 0) return {tables:{}};
  if (Array.isArray(rows) && rows.length>0 && !Array.isArray(rows[0])) {
    // array of objects
    const keys = Object.keys(rows[0]);
    for (const k of keys) cols[k] = [];
    for (const r of rows) {
      for (const k of keys) {
        cols[k].push(coerceValue(r[k]));
      }
    }
  } else if (Array.isArray(rows) && Array.isArray(rows[0])) {
    // array of arrays with header in first row
    const header = rows[0];
    for (const h of header) cols[h] = [];
    for (let i=1;i<rows.length;i++){
      const r = rows[i];
      for (let j=0;j<header.length;j++){
        cols[header[j]].push(coerceValue(r[j]));
      }
    }
  }
  return {tables: {[tableName]: {columns: cols}} };
}

function coerceValue(v){
  if (v === null || v === undefined || v === '') return null;
  if (typeof v === 'number') return v;
  // try number
  const n = Number(String(v));
  if (!isNaN(n)) return n;
  if (typeof v === 'string') return String(v);
  return String(v);
}

function parseCSV(text){
  // RFC4180-like CSV parser: supports quoted fields, embedded newlines, and doubled quotes.
  const rows = [];
  let field = '';
  let row = [];
  let inQuotes = false;
  let i = 0;
  const len = text.length;
  // Normalize line endings by leaving as-is; we handle \r and \n explicitly.
  while (i < len) {
    const ch = text[i];
    if (inQuotes) {
      if (ch === '"') {
        // doubled quote -> literal quote
        if (i+1 < len && text[i+1] === '"') {
          field += '"';
          i += 2;
          continue;
        }
        // end quote
        inQuotes = false;
        i++;
        continue;
      }
      // allow any char (including newlines) inside quotes
      field += ch;
      i++;
      continue;
    }

    if (ch === '"') {
      inQuotes = true;
      i++;
      continue;
    }

    if (ch === ',') {
      row.push(field);
      field = '';
      i++;
      continue;
    }

    if (ch === '\r' || ch === '\n') {
      // end of record
      row.push(field);
      field = '';
      rows.push(row.slice());
      row = [];
      // consume CRLF as one
      if (ch === '\r' && i+1 < len && text[i+1] === '\n') i += 2; else i++;
      continue;
    }

    // regular char
    field += ch;
    i++;
  }

  // push last field/row if any
  if (inQuotes) {
    // unterminated quote -> treat as error by throwing
    throw new Error('unterminated quoted field in CSV');
  }
  if (field !== '' || row.length > 0) {
    row.push(field);
    rows.push(row.slice());
  }
  return rows;
}

