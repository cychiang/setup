## Mobile testing

- Write and run end-to-end tests for iOS and Android apps as Maestro flows under `.maestro/`, following the `maestro` skill. Check the CLI with `maestro --version`.
- Select elements by test ID, not by visible text or coordinates. Pass credentials from environment variables, never in flow files.
- A test job that runs no flows must fail, not pass. Fail on missing secrets instead of skipping, and check the JUnit report has the expected flows.
