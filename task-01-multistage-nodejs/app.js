const express = require('express');
const app = express();
const PORT = process.env.PORT || 3000;

app.use(express.json());

app.get('/health', (req, res) => {
  res.json({ status: 'ok', timestamp: new Date().toISOString() });
});

app.get('/api/items', (req, res) => {
  res.json({ items: ['apple', 'banana', 'cherry'] });
});

app.listen(PORT, () => {
  console.log(`Server running on port ${PORT}`);
});
