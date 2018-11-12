const puppeteer = require('puppeteer');
const pti = require('puppeteer-to-istanbul');

(async () => {
  // const browser = await puppeteer.launch({executablePath: '/path/to/Chrome'});
  const browser = await puppeteer.launch({devtools: true, headless: false});
  const page = await browser.newPage();
  await Promise.all([
    page.coverage.startJSCoverage(),
    page.coverage.startCSSCoverage()
  ]);

  page.on('console', msg => console.log('PAGE LOG:', msg.text()));
  // TODO: serve these files from this process.
  await page.goto('http://127.0.0.1:33355/wct-loader?wct=go'); 
  
  const [jsCoverage, cssCoverage] = await Promise.all([
    page.coverage.stopJSCoverage(),
    page.coverage.stopCSSCoverage(),
  ]);
  // Writes to .nyc_output/out.json
  pti.write(jsCoverage);

  // Just for shits and giggles, this is stupid easy to do and would
  // be great to run for golden tests:
  await page.screenshot({path: 'example.png'});

  await browser.close();
})();
