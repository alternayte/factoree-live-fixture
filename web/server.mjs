// The status page of the parcel service. It listens on port 8080.
import { readFileSync } from "node:fs";
import { createServer } from "node:http";

const services = JSON.parse(readFileSync(new URL("./services.json", import.meta.url), "utf8"));
const rows = services.services.map((name) => `<li>${name}: ready</li>`).join("");
const page = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Parcel status</title></head><body><h1>Parcel status</h1><p>${services.services.length} services</p><ul>${rows}</ul></body></html>`;

createServer((request, response) => {
  if (request.url !== "/") {
    response.writeHead(404).end("not found");
    return;
  }
  response.writeHead(200, { "content-type": "text/html; charset=utf-8" }).end(page);
}).listen(8080, "0.0.0.0");
// The list of the services comes from services.json.
