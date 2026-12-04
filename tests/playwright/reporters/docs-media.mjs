export default class DocsMediaReporter {
  onBegin(_config, suite) {
    this.tests = suite.allTests();
  }

  onEnd(result) {
    if (result.status !== "passed") return;
    const browsers = new Set(this.tests.map(test => test.parent.project().use.browserName));
    const incomplete = this.tests.some(test => test.expectedStatus !== "passed"
      || test.results.length === 0 || test.results.some(result => result.status !== "passed"));
    if (browsers.size !== 2 || !browsers.has("chromium") || !browsers.has("webkit") || incomplete) {
      console.error("Documentation media matrix incomplete: both browsers must pass every selected test without skips.");
      return { status: "failed" };
    }
  }
}
