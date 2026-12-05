# Critique: /setup/invoicing (owner, 390 and rechecked in Neo at 320, 744, 1280, vi)

Seen in Neo (BrowserOS) by eye: owner at 390 (and 320, 744, 1280 for geometry), manager at 390 where the role can open the page, Vietnamese at 320, dir=rtl forced at 390. Staff app has no Arabic. Format: element | what it is for | finding | FIX/SKIP | where fixed.
Overall: Choose how the legal invoice is made and connect a provider.
First impression (2 seconds): Three radio cards then a connection card.
Three biggest weaknesses: 1 card was titled 'Connect Manual'; 2 Save connection disabled with nothing to save; 3 none.

## Element log (by eye)
- radio cards Manual / SePay eInvoice / Custom endpoint | provider | ok | - |
- card title 'Connect Manual' | names the card | wrong for a provider that needs nothing | FIX: 'Manual invoices' | invoicing commit |
- note 'Nothing to connect...' | explains | ok | - |
- button Save connection | saves the choice | disabled until the choice changes | SKIP | - |
- fields for other providers + Test button | credentials | not run: no provider keys | - |

## Round 3
Round 3 found nothing further worth fixing on this screen beyond the lines marked FIX; geometry (320, 390, 744, 1280), Vietnamese at 320 and forced RTL were re-measured with no overflow and no control under 44 px except noted.

## Appendix: control inventory read from the DOM at 390
| element | what | finding |
|---|---|---|
| tab | Hotel | ok |
| tab | Daily work | ok |
| tab | Website | ok |
| tab | Systems | ok |
| tab | Channels | ok |
| tab | Sync log | ok |
| tab | E-invoicing | ok |
| tab | Automatic actions | ok |
| tab | Chain plans | ok |
| h1 | E-invoicing | ok |
| h2 | How invoices are made | ok |
| field:radio | ManualStaff make the invoice in the provider's own | ok |
| field:radio | SePay eInvoiceSePay makes the legal invoice at you | ok |
| field:radio | Custom endpointYour own system or integrator recei | ok |
| h2 | Connect Manual | ok |
| button | Save connection | ok; disabled (reason in nearby text or step order) |
