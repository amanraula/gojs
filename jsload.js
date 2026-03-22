async function testServer(url) {
  const total = 10;
  const start = Date.now();
  const promises = [];
  for (let i = 0; i < total; i++) {
    promises.push(fetch(url));
  }

  await Promise.all(promises);

  const end = Date.now();
  const timeSec = (end - start) / 1000;
  const rps = (total / timeSec).toFixed(2);

  return { total, timeSec, rps };
}

async function compare() {
  console.log("testing go server on port 8080: \n");

  const result = await testServer("http://localhost:8080/ping");

  console.log("Total Requests:", result.total);
  console.log("Total Time:", result.timeSec.toFixed(3), "sec");
  console.log("Requests/sec:", result.rps);
}

compare();