# NFC, phones and door keys

2026-12-02. Short answers first, then the sources. Anything marked "not checked" came from no page I opened.

## Can a web app make a phone act as a door key?

No. Web NFC lets a web page read and write NFC tags, and nothing more. It works only in Chrome on Android (Chrome 89 and later), on HTTPS pages, after the user taps a button and grants the "nfc" permission. It handles NDEF data only. Chrome's page says host card emulation, low-level card access (ISO-DEP, NFC-A/B, NFC-F) and peer-to-peer mode are not supported. A phone running a web page therefore cannot present itself to a lock as a card. iPhone Safari has no Web NFC (not checked on a current page).

Phone keys need one of these:

1. A pass in Apple Wallet or Google Wallet. Apple says guests at supported hotels can tap to unlock with a room key in Wallet on an iPhone or Apple Watch Series 4 or later, and only a select number of hotels support it. Google lists Android 9 or later with NFC on, plus hotel readers that support Hotel Keys and a service provider that manages the accounts. The lock vendor and the hotel software must both take part, so a small hotel cannot add this alone.
2. A native app with the lock vendor's mobile SDK (Salto, Vostio, dormakaba, or Seam as a broker). Not checked in this round. The earlier report says a native app takes 8 to 12 weeks.

Apple Home Key is a home-lock feature. Whether it works for hotel locks was not checked.

## Can an NFC reader at the desk be plugged into the web app?

Only a little.

- WebUSB: a common desk reader (ACR122U) exposes a smart card interface, and Chrome refuses to claim it ("interface implements a protected class", from a developer's report). Old projects such as chrome-nfc used Chrome Apps, which are gone.
- WebHID: the ACR122U is not an HID device, so WebHID cannot see it.
- A tiny local bridge program works: it talks PC/SC to the reader and passes the result to the web page over a local WebSocket or HTTP call. The nfc-pcsc npm package is one way to build it. This came from forum posts and repositories from 2020 to 2022, and I did not test it.
- What a phone can give a reader is not a stay key. At best it gives a pass serial number, and the lock decides if it opens. Reading a phone at the desk does not open any door.

## What is realistic for us

Level A in report.md already covers it: a PIN or key box and wifi shown on the booking page. The one cheap NFC piece is a tag or QR sticker in each room whose URL opens `/stay/<room token>`. Android Chrome can read the tag in the web app, and any phone camera reads the QR. The link opens the "Your room" card, which is shown only once the release rule is met. Do not put the door PIN on the tag.

## Sources

- Chrome for Developers, "Interact with NFC devices on Chrome for Android": https://developer.chrome.com/docs/capabilities/nfc
- MDN, Web NFC API (experimental, limited availability, NDEF only): https://developer.mozilla.org/en-US/docs/Web/API/Web_NFC_API
- Google Wallet hotel key overview: https://developers.google.com/wallet/access/hotel-key
- Apple Platform Security, hotel keys in Wallet: https://support.apple.com/guide/security/sec30bdef041/web
- WebUSB and ACR122U reports: https://github.com/Baseflow/flutter_nfc_kit/blob/master/WebUSB.md and https://github.com/Hankus/chrome-nfc
