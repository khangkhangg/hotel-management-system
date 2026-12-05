# Welcome (owner sees the setup wizard; manager, front desk, revenue go to Today; housekeeping, kitchen go to their home)

Neo at 390 and 1280 as the owner; the front desk redirect to /today was confirmed.

## Overall impression
A short first step with a progress bar, hotel name prefilled, country and VAT empty, two clear ways out.

## First impression
"Step 1 of 8, Your hotel". The purpose is plain.

## Usability
Three fields, Skip for now, Save and continue. Time zone and currency are stated as known from sign-up.

## Hierarchy, consistency, accessibility
One card, one primary button. 0 controls under 44 px at 390 and 1280. The country list is a native select of about 250 countries, which is the right control for that many.

## Findings
| # | Finding | Verdict |
| --- | --- | --- |
| 1 | Owner of the demo hotel lands in setup with no country | SKIP: the test hotel never finished setup; a finished live hotel skips the wizard |
| 2 | "Skip for now" and "Leave setup for now" both leave | SKIP: one is this step, the other the whole wizard |
| 3 | VAT field has no hint of a normal value | SKIP: country-specific |

## Element log
Brand text, Leave setup for now, progress bar, step text, h-title, helper, Hotel name (prefilled), Country select, VAT percent with % unit, time zone line, Skip for now, Save and continue. Steps 2 to 8 are in section 5 (setup), not here. No tooltips.
