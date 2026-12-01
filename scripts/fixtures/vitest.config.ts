// Vitest config used by export.sh inside a faker.js checkout.
import { defineConfig } from 'vitest/config';

export default defineConfig({
  test: {
    setupFiles: ['test/setup.ts', 'test/faker-go-fixtures.setup.ts'],
    include: ['test/modules/*.spec.ts'],
    isolate: false,
    maxWorkers: 1,
    sequence: { shuffle: false },
    reporters: ['dot'],
  },
});
