function runEngine() {
  const symbols = document.getElementById("symbols").value;

  fetch("/engine", {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded" },
    body: "symbols=" + encodeURIComponent(symbols)
  })
  .then(res => res.json())
  .then(data => {
    document.getElementById("output").innerText = data.result;
  });
  
}
