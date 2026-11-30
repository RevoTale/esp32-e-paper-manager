# 017. Show connection status locally and revoke displays at the manager

Accepted. An operator needs to distinguish joining Wi-Fi, reaching the device
listener, verifying TLS, enrolling, and authenticating. Keep a bounded history
on the device, available through a passive USB query. A plain TCP probe cannot
exercise enrollment. The admin UI measures writes on the device link and
records successful authentication separately from delivery confirmation.

A full-screen status may replace dashboard content. The panel owner coalesces
transitions, respects its configured full-refresh interval, skips active
transfers and invalidates the old partial baseline. The next dashboard can
establish a fresh baseline. Diagnostics remain available during cooldown.

Deleting a device removes its pending or enrolled record, cancels its delivery
worker and closes its sockets. A new kit is required to enroll it again.
