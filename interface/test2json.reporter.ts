import type { Reporter, RstestConfig, TestInfo, TestResult } from '@rstest/core';

import path from 'node:path';
import { createInterface } from 'node:readline';

// rstest wraps every file in a synthetic suite with this name. It isn't
// exported, and it would otherwise show up as a test in every package.
const ROOT_SUITE_NAME = 'Rstest:_internal_root_suite';

// Emits rstest results as Go test2json events so gotestsum can render frontend
// tests alongside `go test -json`. Each spec file becomes a "package", describe
// blocks become parent tests and cases become subtests, mirroring Go's
// Test/subtest naming. Events are written to stdout, rstest's default reporter
// is replaced by this one so nothing else of rstest's ends up there.
//
// When forwardStdin is set, test2json lines piped into rstest's stdin (go test
// -json, from cmake/scripts/UnifiedTests.cmake) are written out through the same
// writer. That lets both run in parallel without two processes sharing a pipe,
// where large events could get split and interleaved mid-line.
//
// When filter is set it should be the same pattern rstest was given with -t.
// rstest still reports every test that pattern excluded as skipped, but Go
// doesn't report tests excluded by -run at all, so only matching tests and the
// describe blocks above them are emitted.
export class Test2JsonReporter implements Reporter {
  flushOutputStreams = false;

  private readonly root: string;
  private readonly forwardStdin: boolean;
  private stdinClosed: Promise<void> = Promise.resolve();
  // Tests that have already reported a result. Console output that shows up
  // after a test finished (like jsdom complaining from a timer) is attached to
  // the package instead, gotestsum treats output for a finished test as a new
  // test that never completed and fails it.
  private readonly finished = new Set<string>();
  private readonly filter: RegExp | undefined;
  // Tests and describe blocks that match the filter, or contain something that
  // does. Only used when there is a filter.
  private readonly included = new Set<string>();

  constructor(root: string, forwardStdin: boolean, filter: string | undefined) {
    this.root = root;
    this.forwardStdin = forwardStdin;
    this.filter = filter ? new RegExp(filter) : undefined;
  }

  private key(pkg: string, test: string): string {
    return `${pkg}\0${test}`;
  }

  private isIncluded(pkg: string, test: string): boolean {
    return !this.filter || this.included.has(this.key(pkg, test));
  }

  // Mirrors how rstest matches -t: the full name joined with spaces, or with
  // " > " when the pattern itself contains a ">".
  private matches(filter: RegExp, parents: Array<string> | undefined, name: string): boolean {
    const delimiter = filter.source.includes('>') ? ' > ' : ' ';
    return filter.test([...(parents ?? []), name].join(delimiter));
  }

  private pkg(testPath: string): string {
    return path.relative(this.root, testPath).replace(/\.spec\.tsx?$/, '');
  }

  private name(parents: Array<string> | undefined, name: string): string {
    return [...(parents ?? []), name].join('/').replaceAll(' ', '_');
  }

  private emit(event: Record<string, unknown>): void {
    process.stdout.write(`${JSON.stringify({ Time: new Date().toISOString(), ...event })}\n`);
  }

  private finish(result: TestResult, isPackage: boolean): void {
    const base = {
      Package: this.pkg(result.testPath),
      ...(isPackage ? {} : { Test: this.name(result.parentNames, result.name) }),
    };
    if (base.Test !== undefined) {
      if (!this.isIncluded(base.Package, base.Test)) {
        return;
      }
      this.finished.add(this.key(base.Package, base.Test));
    }
    for (const error of result.errors ?? []) {
      // The stack only carries the assertion message, the diff is what shows
      // what actually differed.
      const details = [error.stack ?? error.message, error.diff].filter(Boolean).join('\n');
      this.emit({ ...base, Action: 'output', Output: `${details}\n` });
    }
    this.emit({
      ...base,
      Action: result.status === 'todo' ? 'skip' : result.status,
      Elapsed: (result.duration ?? 0) / 1000,
    });
  }

  onTestRunStart: Reporter['onTestRunStart'] = () => {
    if (!this.forwardStdin) {
      return;
    }
    const lines = createInterface({ input: process.stdin, crlfDelay: Number.POSITIVE_INFINITY });
    lines.on('line', line => process.stdout.write(`${line}\n`));
    this.stdinClosed = new Promise(resolve => lines.on('close', resolve));
  };

  // Keep rstest alive until whatever is piped in has finished too, and until
  // stdout has drained, since it can be asynchronous when it's a pipe.
  onTestRunEnd: Reporter['onTestRunEnd'] = async () => {
    await this.stdinClosed;
    await new Promise<void>(resolve => process.stdout.write('', () => resolve()));
  };

  onTestFileStart: Reporter['onTestFileStart'] = file => {
    this.emit({ Action: 'start', Package: this.pkg(file.testPath) });
  };

  onTestFileReady: Reporter['onTestFileReady'] = file => {
    const filter = this.filter;
    if (!filter) {
      return;
    }
    const pkg = this.pkg(file.testPath);
    // Returns whether anything at or below this test matched, so describe
    // blocks are kept when one of their cases is.
    const walk = (test: TestInfo): boolean => {
      let matched = test.type === 'case' && this.matches(filter, test.parentNames, test.name);
      if (test.type === 'suite') {
        for (const child of test.tests) {
          matched = walk(child) || matched;
        }
      }
      if (matched) {
        this.included.add(this.key(pkg, this.name(test.parentNames, test.name)));
      }
      return matched;
    };
    for (const test of file.tests) {
      walk(test);
    }
  };

  onTestSuiteStart: Reporter['onTestSuiteStart'] = suite => {
    const pkg = this.pkg(suite.testPath);
    const test = this.name(suite.parentNames, suite.name);
    if (suite.name === ROOT_SUITE_NAME || !this.isIncluded(pkg, test)) {
      return;
    }
    this.emit({ Action: 'run', Package: pkg, Test: test });
  };

  onTestSuiteResult: Reporter['onTestSuiteResult'] = result => {
    if (result.name !== ROOT_SUITE_NAME) {
      this.finish(result, false);
    }
  };

  onTestCaseStart: Reporter['onTestCaseStart'] = info => {
    const pkg = this.pkg(info.testPath);
    const test = this.name(info.parentNames, info.name);
    if (!this.isIncluded(pkg, test)) {
      return;
    }
    this.emit({ Action: 'run', Package: pkg, Test: test });
  };

  onTestCaseResult: Reporter['onTestCaseResult'] = result => this.finish(result, false);

  onTestFileResult: Reporter['onTestFileResult'] = result => this.finish(result, true);

  onUserConsoleLog: Reporter['onUserConsoleLog'] = log => {
    const pkg = this.pkg(log.testPath);
    const test = log.taskName ? this.name(log.taskParentNames, log.taskName) : undefined;
    const attach = test !== undefined && this.isIncluded(pkg, test) && !this.finished.has(this.key(pkg, test));
    this.emit({
      Action: 'output',
      Package: pkg,
      ...(attach ? { Test: test } : {}),
      Output: log.content.endsWith('\n') ? log.content : `${log.content}\n`,
    });
  };
}

// Reporters for an rstest config. When TEST2JSON is set this emits Go test2json
// events on stdout instead of the human readable output, so gotestsum can
// render these tests alongside the Go tests. TEST2JSON_FORWARD_STDIN also
// passes through events piped in on stdin, and TEST2JSON_FILTER is the -t
// pattern rstest was given. See cmake/scripts/UnifiedTests.cmake. root is the
// repository root, test2json packages are named relative to it.
export function test2JsonReporters(root: string): RstestConfig['reporters'] {
  if (process.env.TEST2JSON !== '1') {
    return ['default'];
  }
  return [
    new Test2JsonReporter(root, process.env.TEST2JSON_FORWARD_STDIN === '1', process.env.TEST2JSON_FILTER || undefined),
  ];
}
