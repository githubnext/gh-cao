export default class DocsMediaReporter {
  constructor({ browsers = ["chromium", "webkit"] } = {}) {
    this.requiredBrowsers = browsers;
  }

  onBegin(_config, suite) {
    this.tests = suite.allTests();
  }

  onEnd(result) {
    if (result.status !== "passed") return;
    const browsers = new Set(this.tests.map(test => test.parent.project().use.browserName));
    const incomplete = this.tests.some(test => test.expectedStatus !== "passed"
      || test.results.length === 0 || test.results.some(result => result.status !== "passed"));
    if (browsers.size !== this.requiredBrowsers.length
        || this.requiredBrowsers.some(browser => !browsers.has(browser)) || incomplete) {
      console.error("Documentation media matrix incomplete: every required browser must pass every selected test without skips.");
      return { status: "failed" };
    }
  }
}
