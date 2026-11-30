---
name: financial-statements
description: Generate financial statements (income statement, balance sheet, cash flow) with period-over-period comparison and variance analysis. Use when preparing a monthly or quarterly P&L, closing the books and flagging material variances, comparing actuals to budget, building a financial summary for leadership review, or looking up GAAP presentation requirements and period-end adjustments.
---

# Financial statements

This skill supports financial statement work. It is not financial advice. Qualified financial professionals should review every statement before it is used in reporting or filings.

Use it to produce an income statement with period-over-period comparison and variance analysis. Reference formats for the balance sheet and cash flow statement, GAAP presentation notes (ASC 220, 210, 230) and common period-end adjustments follow the workflow.

Money rules still apply: keep amounts as decimals or integer minor units, state the currency and scale, and make totals reconcile to their parts (see the `money-precision` skill).

## Workflow

### 1. Gather the data

Ask the user for a trial balance, a spreadsheet, or exported statements. If a connected data tool can return them, use it instead. You need:

- Current period revenue and expenses, by account or category.
- Comparison data: prior period, prior year, and budget or forecast if available.
- Known adjustments or reclassifications.

Periods can be monthly (compare prior month and prior year month), quarterly, annual, or year to date (compare the same span of the prior year).

### 2. Build the income statement

Use columns for current period, prior period, variance in amount and percent, budget, and budget variance. Rows follow this order, with a subtotal after each group:

- Revenue (product, service, other), then total revenue.
- Cost of revenue, then gross profit and gross margin.
- Operating expenses (R&D, sales and marketing, G&A), then operating income and operating margin.
- Other income and expense (interest income, interest expense, other), then income before taxes.
- Income tax expense, then net income and net margin.

State the units ("in thousands, unless otherwise noted") above the table.

### 3. Analyze variances

For each line item:

- Dollar variance is current minus comparison. Percent variance is (current - comparison) / |comparison| x 100. Express margin changes in basis points.
- Flag a variance as material when it passes a threshold. Agree the threshold with the user: a fixed amount, a percentage, either one, or a scale by line size. For example, above $10M use $500K or 5%, from $1M to $10M use $100K or 10%, below $1M use $50K or 15%.
- Split each material variance into drivers: volume, rate or price, mix, new or discontinued items, one-time items, timing, and currency.
- For each one, say whether it is favorable or unfavorable, give the business reason, say whether it is temporary or a trend change, and name any follow-up (investigation, forecast update, process change).

### 4. Summarize

Deliver:

1. The formatted income statement with comparisons.
2. Key metrics: revenue growth, gross, operating and net margin, operating expenses as a share of revenue, effective tax rate, each with its change in percentage points.
3. A table of material variances with amount, percent, direction, preliminary driver and action.
4. Follow-up questions for variances you cannot explain from the data.

## GAAP presentation notes

### Income statement (ASC 220, IAS 1)

- Present all income and expense recognized in the period. Classify by function (cost of revenue, R&D, S&M, G&A), which is common in the US, or by nature. If by function, disclose depreciation, amortization and employee benefit costs by nature in the notes.
- Separate operating from non-operating items. Show income tax expense on its own line. Show discontinued operations separately, net of tax. Extraordinary items are not allowed.
- Disaggregate revenue as ASC 606 requires. Classify stock-based compensation within the functional lines and disclose the total in the notes.
- Label non-GAAP measures clearly and reconcile them to GAAP.

### Balance sheet (ASC 210, IAS 1)

- Separate current from non-current. Current means settled or realized within 12 months, or the operating cycle if longer. US practice lists assets from most to least liquid.
- Show receivables net of the allowance for credit losses (ASC 326) and property net of accumulated depreciation.
- Do not amortize goodwill. Test it for impairment annually (ASC 350).
- Recognize right-of-use assets and lease liabilities for leases (ASC 842).

### Cash flow statement (ASC 230, IAS 7)

- Use the indirect method in most cases: start from net income and adjust for non-cash items. The direct method needs a supplemental indirect reconciliation.
- Disclose interest paid and income taxes paid, on the face or in the notes. Disclose non-cash investing and financing activity separately.
- Cash equivalents are highly liquid investments with original maturities of three months or less.

## Reference formats

Balance sheet:

- Current assets: cash and equivalents, short-term investments, accounts receivable (net), inventory, prepaids and other.
- Non-current assets: property and equipment (net), operating lease right-of-use assets, goodwill, intangibles (net), long-term investments, other.
- Current liabilities: accounts payable, accrued liabilities, deferred revenue (current), current portion of debt, current lease liabilities, other.
- Non-current liabilities: long-term debt, deferred revenue, lease liabilities, other.
- Equity: common stock, additional paid-in capital, retained earnings, accumulated other comprehensive income, treasury stock.
- Total assets must equal total liabilities plus equity.

Cash flow statement, indirect method:

- Operating: net income, then non-cash adjustments (depreciation and amortization, stock-based compensation, debt issuance cost amortization, deferred taxes, gains and losses on disposal, impairments), then changes in receivables, inventory, prepaids, payables, accruals, deferred revenue and other liabilities.
- Investing: property purchases, investment purchases and proceeds, acquisitions net of cash acquired.
- Financing: debt issued and repaid, stock issued and repurchased, dividends, debt issuance costs.
- Then the effect of exchange rates, the net change in cash, and beginning and ending cash.

## Period-end adjustments and reclassifications

Adjustments: accruals for expenses incurred and unpaid, deferrals of prepaids and deferred revenue, periodic depreciation and amortization, bad debt provision from aging, inventory write-downs, foreign currency revaluation of monetary balances, current and deferred tax provision, and fair value marks.

Reclassifications: debt maturing within 12 months to current, contra accounts netted against gross balances, intercompany eliminations, discontinued operations to a separate line, equity method share of investee results, and segment assignment.

## Source

Adapted from the `financial-statements` skill in anthropics/knowledge-work-plugins at commit 0f9465302d18cc503f46846404d270678dc2e971, licensed under Apache-2.0 (see `LICENSE.upstream`). Modified: the slash command, connector placeholders and links were removed and the text was shortened.
