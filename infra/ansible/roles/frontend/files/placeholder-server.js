const http = require("http");

const host = process.env.HOSTNAME || "127.0.0.1";
const port = Number(process.env.PORT || 3000);

const server = http.createServer((req, res) => {
  res.writeHead(200, { "Content-Type": "text/plain" });
  res.end("frontend placeholder\n");
});

server.listen(port, host, () => {
  console.log(`Placeholder listening on http://${host}:${port}`);
});
