---
title: Requirements
weight: 3
---

The lighthouse-go package requires Go 1.27 or newer, Node.js 22.19 or newer, Lighthouse, chrome-launcher 1 and Chrome or Chromium. It has no Go module dependencies and does not depend on another Spatie Go port.

Use Lighthouse 13 for new applications. Performance budgets were removed in Lighthouse 12. To run legacy budget audits, install `lighthouse@11.7.1` instead. Current versions no longer have a PWA category or service-worker audit. The wrapper does not recreate removed upstream audits.

CI runs Go tests on Linux, macOS and Windows, with real-browser integration on Linux against Lighthouse 13.7.0 and 11.7.1. Chrome and Node must be installed on the machine executing your application.
