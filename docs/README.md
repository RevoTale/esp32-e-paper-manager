# Documentation

Migration status: original technical material is preserved, but historical
commands can still name the pico-sandbox paths. Use the root Makefile for
current independent build/test commands. Link/path normalization is ongoing.

## Practical guides

- [Portable display setup](portable-setup.md)
- [Rev3 monochrome panel profiles and hardware evidence](monochrome-profiles.md)
- [Refresh on change and the offline indicator](screen-maintenance.md)
- [Upgrade an existing v0.3.0 installation](simple-setup.md#upgrade-a-v030-mobile-installation)
- [Container deployment](container-deployment.md)
- [ESP32 receiver and provisioning](../firmware/esp32/README.md)
- [Current screen API](screen-api.md)
- [Versioned Go client library](go-client.md)
- [Container acceptance evidence](container-acceptance.md)
- [Release procedure and boundaries](releasing.md)
- [Runtime dependency notice audit](runtime-dependency-notices.md)

## Reference

- [HTML/CSS profile](manager-html-css-profile-v2.md)
- [Monochrome conversion and grain debugging](monochrome-rendering.md)
- [Refresh priority](refresh-priority.md)
- [Hardware sources](history/docs/epaper-hardware-sources.md)
- [Code reuse research](history/docs/epaper-code-reuse-research.md)

## Decisions and history

[Decision index](../DECISIONS.md)

Obsolete implementation task lists are retained in Git at checkpoint
`1b60448ddf2fd594bf3e05d3ceafc593f28412c3`, not maintained in this tree:
[Pico/ESP32 migration plans](https://github.com/RevoTale/esp32-e-paper-manager/tree/1b60448ddf2fd594bf3e05d3ceafc593f28412c3/docs/history/remote-epaper/tasks)
and [Pi5 plans](https://github.com/RevoTale/esp32-e-paper-manager/tree/1b60448ddf2fd594bf3e05d3ceafc593f28412c3/docs/history/docs/pi5-service/tasks).
Historical references to those task paths describe that checkpoint. Keep
specifications, ADRs, license evidence and hardware failure records: they
explain current safety and protocol constraints, rather than pending work.

- [Architecture decisions](../decisions/)
- [Hardware debugging history](history/docs/epaper-debugging-history.md)
- [Original requirements and specifications](history/remote-epaper/)
- [ESP32 research](history/esp32/)
- [Historical Blitz probe](history/remote-epaper/blitz-probe/README.md)
- [Separate Pi5 service](history/remote-epaper/deploy/pi5/README.md)
- [Alternate 1.54-inch panel sources](history/remote-epaper/panel154b/SOURCES.md)

Historical documents preserve failed experiments and superseded assumptions;
they are not permission to apply another panel's electrical configuration.
Archived code/build paths refer to the original pico-sandbox checkpoint in the
migration manifest. The Pi5 and Blitz implementations are not this ESP32 product.
In particular, [the old USB manager guide](screen-manager-usb.md) describes the
superseded Blitz/EPS1 implementation, not the current launch procedure.
