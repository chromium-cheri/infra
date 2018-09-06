
## Summary

In 6 of the cases, running separate tasks reproduced the
flakiness in both the point considered stable and the point considered
flaky by findit. That is, the flakiness is more easily observable by
launching separate jobs where each executes on test run. Classified below
as 'NON BATCH REPRO'

In  2 of the cases, running separate tasks failed to reproduce
flakiness on both the stable and flaky revision (as labeled by findit).
That is, the flakiness is observable when running the tests several times
in the same job, but not when running it in separate jobs. Labeled as
'BATCH REPRO'

In 1 of the cases, the separate tasks performed similarly to
Findit, and would have arrived at the same conclusion. Labeled as
'CONFIRMED'. These are perhaps true positives.

| Experiment | Result |
| ---------- | ------ |
| experiment-LinuxTes-74088-external.json | BATCH REPRO |
| experiment-LinuxMSa-11381-SystemNe.json | CONFIRMED |
| experiment-Mac1010T-34509-external.json | NON BATCH REPRO |
| experiment-WebKitWi-39982-virtualo.json | NON BATCH REPRO |
| experiment-Mac1012T-15160-Fullscre.json | NON BATCH REPRO |
| experiment-Mac1012T-15135-Browsing.json | NON BATCH REPRO |
| experiment-Mac1013T-4920-external.json | NON BATCH REPRO |
| experiment-LinuxTSa-25289-LayerTre.json | NON BATCH REPRO |
| experiment-Mac1012T-15053-virtualt.json | BATCH REPRO |

| Result | Tally |
| ------ | ----- |
| CONFIRMED | 1 |
| NON BATCH REPRO | 6 |
| BATCH REPRO | 2 |

### Analysis for flake on [chromium.mac/Mac10.12 Tests/15053](https://findit-for-me.appspot.com/waterfall/flake?ag9zfmZpbmRpdC1mb3ItbWVy5AELEhdNYXN0ZXJGbGFrZUFuYWx5c2lzUm9vdCKtAWNocm9taXVtLm1hYy9NYWMxMC4xMiBUZXN0cy8xNTA1My93ZWJraXRfbGF5b3V0X3Rlc3RzIG9uIEludGVsIEdQVSBvbiBNYWMgb24gTWFjLTEwLjEyLjYvZG1seWRIVmhiQzkwYUhKbFlXUmxaQzltWVhOMEwzTmpjbTlzYkMxaVpXaGhkbWx2Y2k5dmRtVnljMk55YjJ4c0xXSmxhR0YyYVc5eUxtaDBiV3c9DAsSE01hc3RlckZsYWtlQW5hbHlzaXMYAgw)

Test name: ```virtual/threaded/fast/scroll-behavior/overscroll-behavior.html```

Dimensions: ```os:Mac-10.12,cpu:x86-64,pool:Chrome```

Extra args: ```--isolated-script-test-output=${ISOLATED_OUTDIR}/output.json --isolated-script-test-perf-output=${ISOLATED_OUTDIR}/perftest-output.json --gtest_filter=virtual/threaded/fast/scroll-behavior/overscroll-behavior.html --gtest_repeat=1 --test-launcher-retry-limit=0 --gtest_also_run_disabled_tests```


#### Isolated hash:9782610977204f602e16ff2541989a29ff8e91de

- Findit thought this revision was *stable*


- Out of 430:
  - 430 passed
    - Bots: build12-b1...build752-m4
    - Example: [3fc4bafb02820210](https://chromium-swarm.appspot.com/task?id=3fc4bafb02820210)
  - 0 failed
    - Bots: []
    - Example: 


#### Isolated hash:89376709604f9eac1eb9a22845798526ab7c54d9

- Findit thought this revision was *flaky*


- Out of 430:
  - 430 passed
    - Bots: build12-b1...build753-m4
    - Example: [3fc4c2a030b07f10](https://chromium-swarm.appspot.com/task?id=3fc4c2a030b07f10)
  - 0 failed
    - Bots: []
    - Example: 


### Analysis for flake on [chromium.mac/Mac10.13 Tests/4920](https://findit-for-me.appspot.com/waterfall/flake?ag9zfmZpbmRpdC1mb3ItbWVy3wELEhdNYXN0ZXJGbGFrZUFuYWx5c2lzUm9vdCKoAWNocm9taXVtLm1hYy9NYWMxMC4xMyBUZXN0cy80OTIwL3dlYmtpdF9sYXlvdXRfdGVzdHMgb24gSW50ZWwgR1BVIG9uIE1hYyBvbiBNYWMtMTAuMTIuNi9aWGgwWlhKdVlXd3ZkM0IwTDIxbFpHbGhMWE52ZFhKalpTOXRaV1JwWVhOdmRYSmpaUzFqYUdGdVoyVjBlWEJsTFhCc1lYa3VhSFJ0YkE9PQwLEhNNYXN0ZXJGbGFrZUFuYWx5c2lzGAEM)

Test name: ```external/wpt/media-source/mediasource-changetype-play.html```

Dimensions: ```os:Mac-10.13,cpu:x86-64,pool:Chrome```

Extra args: ```--isolated-script-test-output=${ISOLATED_OUTDIR}/output.json --isolated-script-test-perf-output=${ISOLATED_OUTDIR}/perftest-output.json --gtest_filter=external/wpt/media-source/mediasource-changetype-play.html --gtest_repeat=1 --test-launcher-retry-limit=0 --gtest_also_run_disabled_tests```


#### Isolated hash:9506ffa4bb0b187884dd796b13a3c617c63c1b28

- Findit thought this revision was *stable*


- Out of 429:
  - 320 passed
    - Bots: build163-m4...vm999-m4
    - Example: [3fc4fe4984087410](https://chromium-swarm.appspot.com/task?id=3fc4fe4984087410)
  - 109 failed
    - Bots: build10-m9...vm1154-m4
    - Example: [3fc4fd416ab21910](https://chromium-swarm.appspot.com/task?id=3fc4fd416ab21910)


#### Isolated hash:0107b9a819f98db39bbecf7ca3ed64f788c9da02

- Findit thought this revision was *flaky*


- Out of 430:
  - 325 passed
    - Bots: build14-m9...vm999-m4
    - Example: [3fc502e6edf14810](https://chromium-swarm.appspot.com/task?id=3fc502e6edf14810)
  - 105 failed
    - Bots: build13-m9...vm877-m4
    - Example: [3fc502252142a110](https://chromium-swarm.appspot.com/task?id=3fc502252142a110)


### Analysis for flake on [chromium.mac/Mac10.12 Tests/15135](https://findit-for-me.appspot.com/waterfall/flake?ag9zfmZpbmRpdC1mb3ItbWVy1wELEhdNYXN0ZXJGbGFrZUFuYWx5c2lzUm9vdCKgAWNocm9taXVtLm1hYy9NYWMxMC4xMiBUZXN0cy8xNTEzNS9icm93c2VyX3Rlc3RzIG9uIChub25lKSBHUFUgb24gTWFjIG9uIE1hYy0xMC4xMi42L1FuSnZkM05wYm1kRVlYUmhVbVZ0YjNabGNrSnliM2R6WlhKVVpYTjBMbE5sYzNOcGIyNVBibXg1VTNSdmNtRm5aVkpsYlc5MlpXUT0MCxITTWFzdGVyRmxha2VBbmFseXNpcxgBDA)

Test name: ```BrowsingDataRemoverBrowserTest.SessionOnlyStorageRemoved```

Dimensions: ```os:Mac-10.12,cpu:x86-64,pool:Chrome```

Extra args: ```--gtest_shuffle --test-launcher-summary-output=${ISOLATED_OUTDIR}/output.json --gtest_filter=BrowsingDataRemoverBrowserTest.SessionOnlyStorageRemoved --gtest_repeat=1 --test-launcher-retry-limit=0 --gtest_also_run_disabled_tests```


#### Isolated hash:adcf8a0d293fd8840acf4e89ab780f1d8d7c71dd

- Findit thought this revision was *stable*


- Out of 430:
  - 419 passed
    - Bots: build12-b1...build752-m4
    - Example: [3fc4cbb12e7e0e10](https://chromium-swarm.appspot.com/task?id=3fc4cbb12e7e0e10)
  - 11 failed
    - Bots: build249-m9...build752-m4
    - Example: [3fc4d4d7993b5a10](https://chromium-swarm.appspot.com/task?id=3fc4d4d7993b5a10)


#### Isolated hash:f9b72e77d787179a1b230582775d2199c8cac582

- Findit thought this revision was *flaky*


- Out of 430:
  - 413 passed
    - Bots: build12-b1...build753-m4
    - Example: [3fc4d91d73d57810](https://chromium-swarm.appspot.com/task?id=3fc4d91d73d57810)
  - 17 failed
    - Bots: build211-m4...build750-m4
    - Example: [3fc4dd5bab9f6910](https://chromium-swarm.appspot.com/task?id=3fc4dd5bab9f6910)


### Analysis for flake on [chromium.linux/Linux Tests (dbg)(1)/74088](https://findit-for-me.appspot.com/waterfall/flake?ag9zfmZpbmRpdC1mb3ItbWVyxQELEhdNYXN0ZXJGbGFrZUFuYWx5c2lzUm9vdCKOAWNocm9taXVtLmxpbnV4L0xpbnV4IFRlc3RzIChkYmcpKDEpLzc0MDg4L3dlYmtpdF9sYXlvdXRfdGVzdHMvWlhoMFpYSnVZV3d2ZDNCMEwyMWxaR2xoTFhOdmRYSmpaUzl0WldScFlYTnZkWEpqWlMxamFHRnVaMlYwZVhCbExYQnNZWGt1YUhSdGJBPT0MCxITTWFzdGVyRmxha2VBbmFseXNpcxgBDA)

Test name: ```external/wpt/media-source/mediasource-changetype-play.html```

Dimensions: ```os:Ubuntu-14.04,cpu:x86-64,pool:Chrome```

Extra args: ```--debug --isolated-script-test-output=${ISOLATED_OUTDIR}/output.json --isolated-script-test-perf-output=${ISOLATED_OUTDIR}/perftest-output.json --gtest_filter=external/wpt/media-source/mediasource-changetype-play.html --gtest_repeat=1 --test-launcher-retry-limit=0 --gtest_also_run_disabled_tests```


#### Isolated hash:b6a9643e1503f91ca4cb60a45db22281553dc484

- Findit thought this revision was *stable*


- Out of 430:
  - 430 passed
    - Bots: gce-trusty-02248837-us-east1-b-05bm...gce-trusty-canary-adbb6000-us-central1-c-ts6p
    - Example: [3fc4728690aaf910](https://chromium-swarm.appspot.com/task?id=3fc4728690aaf910)
  - 0 failed
    - Bots: []
    - Example: 


#### Isolated hash:6f4886a560dcddfb0b929cb223b1c0f5dea9f61b

- Findit thought this revision was *flaky*


- Out of 430:
  - 430 passed
    - Bots: gce-trusty-02248837-us-east1-b-05bm...gce-trusty-canary-adbb6000-us-central1-c-zrjd
    - Example: [3fc47cd49a941f10](https://chromium-swarm.appspot.com/task?id=3fc47cd49a941f10)
  - 0 failed
    - Bots: []
    - Example: 


### Analysis for flake on [chromium.memory/Linux MSan Tests/11381](https://findit-for-me.appspot.com/waterfall/flake?ag9zfmZpbmRpdC1mb3ItbWVy4AELEhdNYXN0ZXJGbGFrZUFuYWx5c2lzUm9vdCKpAWNocm9taXVtLm1lbW9yeS9MaW51eCBNU2FuIFRlc3RzLzExMzgxL25ldHdvcmtfc2VydmljZV9icm93c2VyX3Rlc3RzL1UzbHpkR1Z0VG1WMGQyOXlhME52Ym5SbGVIUXZUbVYwZDI5eWEwTnZiblJsZUhSRGIyNW1hV2QxY21GMGFXOXVRbkp2ZDNObGNsUmxjM1F1VUhKdmVIbERiMjVtYVdjdk1BPT0MCxITTWFzdGVyRmxha2VBbmFseXNpcxgBDA)

Test name: ```SystemNetworkContext/NetworkContextConfigurationBrowserTest.ProxyConfig/0```

Dimensions: ```os:Ubuntu-14.04,cpu:x86-64,pool:Chrome```

Extra args: ```--enable-features=NetworkService --test-launcher-print-test-stdio=always --test-launcher-summary-output=${ISOLATED_OUTDIR}/output.json --gtest_filter=SystemNetworkContext/NetworkContextConfigurationBrowserTest.ProxyConfig/0 --gtest_repeat=1 --test-launcher-retry-limit=0 --gtest_also_run_disabled_tests```


#### Isolated hash:2e81724870e883c9cd350d5743610169f91e0992

- Findit thought this revision was *stable*


- Out of 430:
  - 430 passed
    - Bots: gce-trusty-02248837-us-east1-b-02k5...gce-trusty-canary-adbb6000-us-central1-c-w1j0
    - Example: [3fc3ee91786dba10](https://chromium-swarm.appspot.com/task?id=3fc3ee91786dba10)
  - 0 failed
    - Bots: []
    - Example: 


#### Isolated hash:65e5223793d2ad0c3f46e8c90fd8eb7f8a10c61c

- Findit thought this revision was *flaky*


- Out of 430:
  - 328 passed
    - Bots: gce-trusty-02248837-us-east1-b-07z0...gce-trusty-canary-adbb6000-us-central1-c-vcww
    - Example: [3fc3fab762936910](https://chromium-swarm.appspot.com/task?id=3fc3fab762936910)
  - 102 failed
    - Bots: gce-trusty-02248837-us-east1-b-1tw9...gce-trusty-canary-adbb6000-us-central1-c-wgbn
    - Example: [3fc4026c38d53f10](https://chromium-swarm.appspot.com/task?id=3fc4026c38d53f10)


### Analysis for flake on [chromium.mac/Mac10.10 Tests/34509](https://findit-for-me.appspot.com/waterfall/flake?ag9zfmZpbmRpdC1mb3ItbWVy4QELEhdNYXN0ZXJGbGFrZUFuYWx5c2lzUm9vdCKqAWNocm9taXVtLm1hYy9NYWMxMC4xMCBUZXN0cy8zNDUwOS93ZWJraXRfbGF5b3V0X3Rlc3RzIG9uIChub25lKSBHUFUgb24gTWFjIG9uIE1hYy0xMC4xMC41L1pYaDBaWEp1WVd3dmQzQjBMMjFsWkdsaExYTnZkWEpqWlM5dFpXUnBZWE52ZFhKalpTMWphR0Z1WjJWMGVYQmxMWEJzWVhrdWFIUnRiQT09DAsSE01hc3RlckZsYWtlQW5hbHlzaXMYAQw)

Test name: ```external/wpt/media-source/mediasource-changetype-play.html```

Dimensions: ```os:Mac-10.10,cpu:x86-64,pool:Chrome```

Extra args: ```--isolated-script-test-output=${ISOLATED_OUTDIR}/output.json --isolated-script-test-perf-output=${ISOLATED_OUTDIR}/perftest-output.json --gtest_filter=external/wpt/media-source/mediasource-changetype-play.html --gtest_repeat=1 --test-launcher-retry-limit=0 --gtest_also_run_disabled_tests```


#### Isolated hash:504b8de9cea05c93b515a3d675f670e459d7f49a

- Findit thought this revision was *stable*


- Out of 430:
  - 426 passed
    - Bots: vm117-m1...vm99-m1
    - Example: [3fc49e7478759910](https://chromium-swarm.appspot.com/task?id=3fc49e7478759910)
  - 4 failed
    - Bots: vm121-m1...vm62-m1
    - Example: [3fc4a1e25fc9fc10](https://chromium-swarm.appspot.com/task?id=3fc4a1e25fc9fc10)


#### Isolated hash:25a2d8907b61d762843f03e6968c1430f37714f4

- Findit thought this revision was *flaky*


- Out of 430:
  - 423 passed
    - Bots: vm117-m1...vm99-m1
    - Example: [3fc4aab8fb22f710](https://chromium-swarm.appspot.com/task?id=3fc4aab8fb22f710)
  - 7 failed
    - Bots: vm124-m1...vm64-m1
    - Example: [3fc4a7db45cf8810](https://chromium-swarm.appspot.com/task?id=3fc4a7db45cf8810)


### Analysis for flake on [chromium.memory/Linux TSan Tests/25289](https://findit-for-me.appspot.com/waterfall/flake?ag9zfmZpbmRpdC1mb3ItbWVy0wELEhdNYXN0ZXJGbGFrZUFuYWx5c2lzUm9vdCKcAWNocm9taXVtLm1lbW9yeS9MaW51eCBUU2FuIFRlc3RzLzI1Mjg5L2NjX3VuaXR0ZXN0cy9UR0Y1WlhKVWNtVmxTRzl6ZEZScGJHVnpWR1Z6ZEZCaGNuUnBZV3hKYm5aaGJHbGtZWFJwYjI0dVVHRnlkR2xoYkZKaGMzUmxjbDlUYVc1bmJHVlVhSEpsWVdSZlQyNWxRMjl3ZVE9PQwLEhNNYXN0ZXJGbGFrZUFuYWx5c2lzGAEM)

Test name: ```LayerTreeHostTilesTestPartialInvalidation.PartialRaster_SingleThread_OneCopy```

Dimensions: ```os:Ubuntu-14.04,cpu:x86-64,pool:Chrome```

Extra args: ```--test-launcher-print-test-stdio=always --test-launcher-summary-output=${ISOLATED_OUTDIR}/output.json --gtest_filter=LayerTreeHostTilesTestPartialInvalidation.PartialRaster_SingleThread_OneCopy --gtest_repeat=1 --test-launcher-retry-limit=0 --gtest_also_run_disabled_tests```


#### Isolated hash:bbd75f6a8ed23a4fa395274708309c14490f10e9

- Findit thought this revision was *stable*


- Out of 430:
  - 400 passed
    - Bots: gce-trusty-02248837-us-east1-b-10fc...gce-trusty-canary-adbb6000-us-central1-c-ztcz
    - Example: [3fc48bb26f92a010](https://chromium-swarm.appspot.com/task?id=3fc48bb26f92a010)
  - 30 failed
    - Bots: gce-trusty-02248837-us-east1-b-06qr...gce-trusty-canary-adbb6000-us-central1-c-vcww
    - Example: [3fc4865f89daef10](https://chromium-swarm.appspot.com/task?id=3fc4865f89daef10)


#### Isolated hash:bbd75f6a8ed23a4fa395274708309c14490f10e9

- Findit thought this revision was *flaky*


- Out of 430:
  - 415 passed
    - Bots: gce-trusty-02248837-us-east1-b-05bm...gce-trusty-canary-adbb6000-us-central1-c-ztcz
    - Example: [3fc490a3df134d10](https://chromium-swarm.appspot.com/task?id=3fc490a3df134d10)
  - 15 failed
    - Bots: gce-trusty-02248837-us-east1-b-hxk2...gce-trusty-02248837-us-west1-c-zdgh
    - Example: [3fc48fc124dabd10](https://chromium-swarm.appspot.com/task?id=3fc48fc124dabd10)


### Analysis for flake on [chromium.mac/Mac10.12 Tests/15160](https://findit-for-me.appspot.com/waterfall/flake?ag9zfmZpbmRpdC1mb3ItbWVy7QELEhdNYXN0ZXJGbGFrZUFuYWx5c2lzUm9vdCK2AWNocm9taXVtLm1hYy9NYWMxMC4xMiBUZXN0cy8xNTE2MC9pbnRlcmFjdGl2ZV91aV90ZXN0cyBvbiBJbnRlbCBHUFUgb24gTWFjIG9uIE1hYy0xMC4xMi42L1JuVnNiSE5qY21WbGJrTnZiblJ5YjJ4c1pYSkpiblJsY21GamRHbDJaVlJsYzNRdVRXOTFjMlZNYjJOclUybHNaVzUwUVdaMFpYSlVZWEpuWlhSVmJteHZZMnM9DAsSE01hc3RlckZsYWtlQW5hbHlzaXMYAQw)

Test name: ```FullscreenControllerInteractiveTest.MouseLockSilentAfterTargetUnlock```

Dimensions: ```os:Mac-10.12,cpu:x86-64,pool:Chrome```

Extra args: ```--test-launcher-summary-output=${ISOLATED_OUTDIR}/output.json --gtest_filter=FullscreenControllerInteractiveTest.MouseLockSilentAfterTargetUnlock --gtest_repeat=1 --test-launcher-retry-limit=0 --gtest_also_run_disabled_tests```


#### Isolated hash:1caa0d1c54a0ad7f1546e32b0002b8237969a9fb

- Findit thought this revision was *stable*


- Out of 430:
  - 421 passed
    - Bots: build12-b1...build753-m4
    - Example: [3fc4e430c12a3710](https://chromium-swarm.appspot.com/task?id=3fc4e430c12a3710)
  - 9 failed
    - Bots: build215-m4...build662-m4
    - Example: [3fc4e0092ae64d10](https://chromium-swarm.appspot.com/task?id=3fc4e0092ae64d10)


#### Isolated hash:3611ed394f3c63dd4ff842a66a897376290c67f4

- Findit thought this revision was *flaky*


- Out of 430:
  - 420 passed
    - Bots: build12-b1...build752-m4
    - Example: [3fc4f2e82f970510](https://chromium-swarm.appspot.com/task?id=3fc4f2e82f970510)
  - 10 failed
    - Bots: build215-m4...build736-m4
    - Example: [3fc4f010d717ae10](https://chromium-swarm.appspot.com/task?id=3fc4f010d717ae10)


### Analysis for flake on [chromium.webkit/WebKit Win10/39982](https://findit-for-me.appspot.com/waterfall/flake?ag9zfmZpbmRpdC1mb3ItbWVy3gELEhdNYXN0ZXJGbGFrZUFuYWx5c2lzUm9vdCKnAWNocm9taXVtLndlYmtpdC9XZWJLaXQgV2luMTAvMzk5ODIvd2Via2l0X2xheW91dF90ZXN0cyBvbiBXaW5kb3dzLTEwLTE1MDYzL2RtbHlkSFZoYkM5dmRYUnZabUpzYVc1ckxXTnZjbk12YUhSMGNDOTBaWE4wY3k5NGJXeG9kSFJ3Y21WeGRXVnpkQzl5WlhOd2IyNXpaUzFxYzI5dUxtaDBiV3c9DAsSE01hc3RlckZsYWtlQW5hbHlzaXMYAQw)

Test name: ```virtual/outofblink-cors/http/tests/xmlhttprequest/response-json.html```

Dimensions: ```os:Windows-10,cpu:x86-64,pool:Chrome```

Extra args: ```--isolated-script-test-output=${ISOLATED_OUTDIR}/output.json --isolated-script-test-perf-output=${ISOLATED_OUTDIR}/perftest-output.json --gtest_filter=virtual/outofblink-cors/http/tests/xmlhttprequest/response-json.html --gtest_repeat=1 --test-launcher-retry-limit=0 --gtest_also_run_disabled_tests```


#### Isolated hash:72adc1271b60cc705a1edf682a69e1826245cd36

- Findit thought this revision was *stable*


- Out of 430:
  - 421 passed
    - Bots: build121-b1...win10-727f49a0-us-west1-c-vv7b
    - Example: [3fc5110fb64a1810](https://chromium-swarm.appspot.com/task?id=3fc5110fb64a1810)
  - 9 failed
    - Bots: vm1349-m4...vm642-m4
    - Example: [3fc51722615c0b10](https://chromium-swarm.appspot.com/task?id=3fc51722615c0b10)


#### Isolated hash:c5307696b6c86f24f9f7740271a2b221abada638

- Findit thought this revision was *flaky*


- Out of 430:
  - 425 passed
    - Bots: build121-b1...win10-727f49a0-us-west1-c-vr8m
    - Example: [3fc5180310020c10](https://chromium-swarm.appspot.com/task?id=3fc5180310020c10)
  - 5 failed
    - Bots: vm1357-m4...vm252-m4
    - Example: [3fc51ce957513510](https://chromium-swarm.appspot.com/task?id=3fc51ce957513510)

