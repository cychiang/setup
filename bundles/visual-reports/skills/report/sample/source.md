Invented example. No real shop, people or numbers.

Checkout got slow on Tuesday. The median time to pay went from 1.2 s in week 1 to 1.3 s in week 2, 1.4 s in week 3,
2.9 s in week 4 and 3.4 s in week 5. We traced 200 slow payments. On average 2.1 s of each payment was spent on address
lookup, 0.7 s on the payment provider, 0.4 s on stock checks and 0.2 s on everything else. The address service started
retrying three times after its timeout was raised in week 4. We inferred that from the config history and did not reproduce
it. Orders fell 6% in week 5, but there was also a holiday, so we cannot say how much of that is due to the delay.
Proposed: put the timeout back to 500 ms, cache addresses for a day, then alert when the median passes 2 s.
Nothing has been changed yet. Mobile was not measured.
