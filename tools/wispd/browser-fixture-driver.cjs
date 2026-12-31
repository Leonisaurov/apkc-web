// Conductor exclusivo de pruebas. La aplicación no carga Playwright ni un CDN.
const { pathToFileURL } = require("node:url");
const engine = process.env.APKC_WISP_BROWSER_ENGINE;
const modulePath = process.env.APKC_WISP_PLAYWRIGHT_MODULE;
const url = new URL(process.argv[2]);
if (!["chromium","firefox","webkit"].includes(engine) || !modulePath ||
    url.protocol !== "http:" || url.hostname !== "127.0.0.1") {
  throw new Error("Solo se admite una fixture HTTP local y un motor de prueba explícito");
}
(async () => {
  const playwright = await import(pathToFileURL(modulePath).href);
  const browser = await playwright[engine].launch({ headless: true });
  const context = await browser.newContext();
  const page = await context.newPage();
  page.on("pageerror", e => console.error("Error de página:", e));
  await page.goto(url.href);
  console.log(engine + " " + browser.version());
  await new Promise(resolve => {
    process.once("SIGTERM", resolve);
    process.once("SIGINT", resolve);
    browser.once("disconnected", resolve);
  });
  await browser.close();
})().catch(e => { console.error(e); process.exitCode = 1; });
