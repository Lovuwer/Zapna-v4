/// <reference types="@testing-library/react-native" />

import React from 'react';
import { expect, test } from 'bun:test';
import type * as Rntl from '@testing-library/react-native';

test('RNTL v14 awaits render and semantic accessibility assertions', async () => {
  // Bun's CommonJS view keeps RNTL's live `screen` export intact after render.
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const rntl = require('@testing-library/react-native') as typeof Rntl;
  await rntl.render(
    React.createElement(
      'View',
      {
        accessible: true,
        role: 'button',
        'aria-label': 'Continue',
        'aria-disabled': true,
      },
      React.createElement('Text', null, 'Continue'),
    ),
  );

  const continueButton = await rntl.screen.findByRole('button', { name: 'Continue' });
  expect(continueButton).toBeOnTheScreen();
  expect(continueButton).toBeDisabled();
  expect(continueButton).toHaveAccessibleName('Continue');
});
