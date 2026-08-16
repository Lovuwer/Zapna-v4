/// <reference types="@testing-library/react-native" />

import { expect, test } from 'bun:test';

test('RNTL v14 accessibility smoke runs in an isolated Bun module graph', async () => {
  const projectRoot = `${import.meta.dir}/../../..`;
  const subprocess = Bun.spawn(
    [
      process.execPath,
      'test',
      '--preload',
      './src/test/rntl-preload.ts',
      './src/test/rntl-accessibility.case.tsx',
    ],
    {
      cwd: projectRoot,
      stdout: 'pipe',
      stderr: 'pipe',
    },
  );

  const [stdout, stderr, exitCode] = await Promise.all([
    new Response(subprocess.stdout).text(),
    new Response(subprocess.stderr).text(),
    subprocess.exited,
  ]);

  expect(exitCode, `${stdout}\n${stderr}`).toBe(0);
});
