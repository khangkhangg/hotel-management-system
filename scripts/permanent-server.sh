#!/usr/bin/env bash
# The permanent local server: API on 8200, web on 5300, on the database hotel_pms_local.
# The database is seeded once and never dropped, so the seed data stays across restarts.
# Sign in at http://127.0.0.1:5300/api/test/login?email=owner@hotel.com (lan, mai, owner ... @hotel.com).
export KEEP_DB=hotel_pms_local
exec bash "$(dirname "$0")/dev-instance.sh" 8200 5300
