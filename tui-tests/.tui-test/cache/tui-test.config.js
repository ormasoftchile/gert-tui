//# hash=0e57c9c7ced01b1968f05dbd831eaa8f
//# sourceMappingURL=tui-test.config.js.map

import { defineConfig } from '@microsoft/tui-test';
export default defineConfig({
    // Test file pattern (default: **/*.@(spec|test).?(c|m)[jt]s?(x))
    testMatch: 'specs/**/*.spec.ts',
    // Run tests serially for consistent PTY behavior
    workers: 1,
    // Retry flaky tests
    retries: 2,
    // Trace for debugging (stored in tui-traces/ by default)
    trace: true,
    // Global timeout
    timeout: 30000
});
