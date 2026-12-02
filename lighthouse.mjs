import {readFileSync} from 'node:fs';

const input = JSON.parse(readFileSync(0, 'utf8'));
let launcher;
let stopping = false;
async function stop() {
    if (stopping) return;
    stopping = true;
    await launcher?.killAll();
    process.exit(1);
}
process.on('SIGTERM', stop);
process.on('SIGINT', stop);

try {
    const {default: lighthouse} = await import('lighthouse');
    launcher = await import('chrome-launcher');
    const chrome = await launcher.launch(input.chromeOptions);
    const flags = {logLevel: 'error', port: chrome.port};
    if (input.maxWaitForLoad !== null) flags.maxWaitForLoad = input.maxWaitForLoad;
    const result = await lighthouse(input.url, flags, input.lighthouseConfig);
    // Custom output settings can omit JSON or reorder formats. Always use lhr.
    const {ReportGenerator} = await import('lighthouse/report/generator/report-generator.js');
    const output = JSON.stringify({
        report: [result.lhr, ReportGenerator.generateReport(result.lhr, 'html')],
        runtimeError: result.lhr.runtimeError ?? null,
    });
    await new Promise((resolve, reject) => {
        process.stdout.write(output, error => error ? reject(error) : resolve());
    });
} catch (error) {
    console.error(error.stack ?? String(error));
    process.exitCode = 1;
} finally {
    await launcher?.killAll();
}
