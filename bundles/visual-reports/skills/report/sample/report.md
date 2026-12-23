---
title: Address lookup makes checkout almost three times slower
question: Why did checkout get slow, and what should we do?
collection: examples
topic: slow-checkout
lang: en
style: brief
updated: 2026-12-23
sources: source.md
---

Paying now takes 3.4 s, up from 1.2 s. Most of it is spent waiting for address lookup. Put its timeout back to 500 ms first. Nothing has been changed yet.

```facts
3.4 s | median time to pay in week 5
2.1 s | of that is address lookup
6% | fewer orders in week 5, which also had a holiday
```

## It got slow in week 4

That is when the address timeout was raised.

```line
title: Time to pay jumped in week 4
unit: Seconds, median
---
Week 1 | 1.2
Week 2 | 1.3
Week 3 | 1.4
Week 4 | 2.9
Week 5 | 3.4
```

## Address lookup is the largest part

```bars
title: Where the time goes in a slow payment
unit: Seconds, average of 200 traced payments
---
*Address lookup | 2.1
Payment provider | 0.7
Stock checks | 0.4
Everything else | 0.2
```

## Why one setting costs so much

```flow
title: A longer timeout is paid for on every retry
---
Raised timeout -> *Address lookup :: longer wait
Three retries -> *Address lookup :: repeats the wait
*Address lookup -> Slow checkout :: 2.1 s
```

## What to do

```steps
title: Undo first, then prevent
---
*Restore the timeout | Back to 500 ms.
Cache addresses | Keep each one for a day.
Add an alert | When the median passes 2 s.
```

```open
The retry cause is inferred from config history, not reproduced.
The holiday may explain part of the drop in orders.
Mobile was not measured.
```
